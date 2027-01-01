package library

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"

	"mira/internal/config"
	"mira/internal/model"
	"mira/internal/store"
)

var (
	ErrScanning = errors.New("scanning")
	ErrBusy     = errors.New("busy")
	ErrInvalid  = errors.New("invalid")
	ErrConflict = errors.New("conflict")
	ErrTooLarge = errors.New("too large")
)

// trashDirName is the hidden folder inside a library root where deleted albums
// are parked. The leading dot keeps it out of scans (walkLibrary skips dot dirs),
// so a deleted album never comes back as a ghost album.
const trashDirName = ".mira-trash"

// OpError carries a user-facing Chinese message while still supporting errors.Is
// against the sentinel kinds above.
type OpError struct {
	Kind error
	Msg  string
}

func (e *OpError) Error() string { return e.Msg }
func (e *OpError) Unwrap() error { return e.Kind }

func opErr(kind error, format string, args ...any) error {
	return &OpError{Kind: kind, Msg: fmt.Sprintf(format, args...)}
}

type Manager struct {
	cfg   config.Config
	store *store.Store

	mu      sync.Mutex
	job     *model.ScanJob
	cancel  context.CancelFunc
	running bool
	uploads int

	uploadMu    sync.Mutex
	wallViewers atomic.Int64
}

func New(cfg config.Config, st *store.Store) *Manager {
	return &Manager{cfg: cfg, store: st}
}

func (m *Manager) AddWallViewer()    { m.wallViewers.Add(1) }
func (m *Manager) RemoveWallViewer() { m.wallViewers.Add(-1) }
func (m *Manager) ActiveWallViewers() int64 {
	return m.wallViewers.Load()
}

func (m *Manager) IsScanning() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.running
}

func copyJob(j *model.ScanJob) *model.ScanJob {
	if j == nil {
		return nil
	}
	cp := *j
	cp.LibraryIDs = append([]string(nil), j.LibraryIDs...)
	cp.LibraryNames = append([]string(nil), j.LibraryNames...)
	cp.Errors = append([]string(nil), j.Errors...)
	return &cp
}

// ScanStatus returns the live job, or the last persisted job after a restart.
func (m *Manager) ScanStatus() *model.ScanJob {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.job != nil {
		return copyJob(m.job)
	}
	return m.store.LastJob()
}

func (m *Manager) updateJob(fn func(*model.ScanJob)) {
	m.mu.Lock()
	if m.job != nil {
		fn(m.job)
	}
	m.mu.Unlock()
}

func newJobID() string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return "scan_" + hex.EncodeToString(b)
}

// StartScan begins a manual index/thumbnail pass. There is deliberately no
// timer, watcher or startup hook that calls this: only an explicit user action.
func (m *Manager) StartScan(libIDs []string) (*model.ScanJob, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.running {
		return nil, opErr(ErrScanning, "正在整理照片库，请稍候")
	}
	if m.uploads > 0 {
		return nil, opErr(ErrBusy, "正在上传照片，请稍候再整理")
	}
	all := m.store.Libraries()
	if len(all) == 0 {
		return nil, opErr(ErrInvalid, "还没有照片库，请先添加照片库位置")
	}
	var selected []model.Library
	if len(libIDs) == 0 {
		selected = all
	} else {
		seen := make(map[string]bool)
		for _, id := range libIDs {
			if seen[id] {
				continue
			}
			seen[id] = true
			found := false
			for _, l := range all {
				if l.ID == id {
					selected = append(selected, l)
					found = true
					break
				}
			}
			if !found {
				return nil, opErr(store.ErrNotFound, "照片库不存在")
			}
		}
	}
	if len(selected) == 0 {
		return nil, opErr(ErrInvalid, "没有可整理的照片库")
	}
	ids := make([]string, 0, len(selected))
	names := make([]string, 0, len(selected))
	for _, l := range selected {
		ids = append(ids, l.ID)
		names = append(names, l.Name)
	}
	ctx, cancel := context.WithCancel(context.Background())
	job := &model.ScanJob{
		ID:           newJobID(),
		LibraryIDs:   ids,
		LibraryNames: names,
		Phase:        "walking",
		Running:      true,
		StartedAt:    time.Now().Unix(),
		Errors:       []string{},
	}
	m.job = job
	m.cancel = cancel
	m.running = true
	go m.runScan(ctx, job, selected)
	return copyJob(job), nil
}

func (m *Manager) CancelScan() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.running || m.cancel == nil {
		return opErr(ErrInvalid, "当前没有正在进行的整理")
	}
	m.cancel()
	return nil
}

func (m *Manager) finishJob(phase string, jobErr string) {
	m.mu.Lock()
	if m.job != nil {
		m.job.Phase = phase
		m.job.Running = false
		m.job.FinishedAt = time.Now().Unix()
		m.job.Current = ""
		if jobErr != "" {
			m.job.Errors = append(m.job.Errors, jobErr)
		}
	}
	m.running = false
	m.cancel = nil
	last := copyJob(m.job)
	m.mu.Unlock()

	if last != nil {
		m.store.SetLastJob(last)
		if err := m.store.Save(); err != nil {
			slog.Error("save index after scan", "error", err)
		}
		slog.Info("scan finished", "job", last.ID, "phase", last.Phase, "total", last.Total,
			"added", last.Added, "updated", last.Updated, "removed", last.Removed,
			"skipped", last.Skipped, "failed", last.Failed)
	}
}

// ---- library management ----

func (m *Manager) AddLibrary(name, path string, scan bool) (model.Library, *model.ScanJob, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return model.Library{}, nil, opErr(ErrInvalid, "请填写照片库目录")
	}
	if strings.ContainsRune(path, '\x00') || !filepath.IsAbs(path) {
		return model.Library{}, nil, opErr(ErrInvalid, "请填写容器内的绝对路径，例如 /photos")
	}
	path = filepath.Clean(path)
	if err := m.validateLibraryPath(path); err != nil {
		return model.Library{}, nil, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return model.Library{}, nil, opErr(ErrInvalid, "目录不存在或无法访问：%s", path)
	}
	if !info.IsDir() {
		return model.Library{}, nil, opErr(ErrInvalid, "路径不是文件夹：%s", path)
	}
	existing := m.store.Libraries()
	for _, l := range existing {
		if l.Path == path || store.IsPathInside(l.Path, path) || store.IsPathInside(path, l.Path) {
			return model.Library{}, nil, opErr(ErrConflict, "与已有照片库路径重叠：%s", l.Path)
		}
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name = filepath.Base(path)
	}
	name = truncateRunes(name, 40)
	if name == "" || name == "." || name == "/" {
		name = "照片库"
	}

	m.mu.Lock()
	if m.running {
		m.mu.Unlock()
		return model.Library{}, nil, opErr(ErrScanning, "正在整理照片库，请稍候")
	}
	if m.uploads > 0 {
		m.mu.Unlock()
		return model.Library{}, nil, opErr(ErrBusy, "正在上传照片，请稍候")
	}
	m.mu.Unlock()

	lib := model.Library{
		ID:        store.NewLibraryID(),
		Name:      name,
		Path:      path,
		CreatedAt: time.Now().Unix(),
		IsDefault: len(existing) == 0,
	}
	if err := m.store.AddLibrary(lib); err != nil {
		if errors.Is(err, store.ErrConflict) {
			return model.Library{}, nil, opErr(ErrConflict, "该目录已经在照片库中")
		}
		return model.Library{}, nil, err
	}
	slog.Info("library added", "id", lib.ID, "path", lib.Path)
	var job *model.ScanJob
	if scan {
		j, err := m.StartScan([]string{lib.ID})
		if err != nil {
			// The library is registered; the UI will show it as waiting to be organized.
			slog.Warn("library added but scan did not start", "id", lib.ID, "error", err)
		} else {
			job = j
		}
	}
	return lib, job, nil
}

func (m *Manager) validateLibraryPath(path string) error {
	if store.IsPathInside(m.cfg.DataDir, path) || store.IsPathInside(path, m.cfg.DataDir) {
		return opErr(ErrInvalid, "照片库不能选择数据目录，也不能选择数据目录的上级目录")
	}
	blocked := []string{"/proc", "/sys", "/dev", "/etc", "/bin", "/sbin", "/usr", "/lib", "/boot", "/run", "/var/lib/docker"}
	for _, b := range blocked {
		if path == b || store.IsPathInside(b, path) {
			return opErr(ErrInvalid, "不能将系统目录设为照片库：%s", path)
		}
	}
	return nil
}

func (m *Manager) RemoveLibrary(id string) error {
	m.mu.Lock()
	if m.running {
		m.mu.Unlock()
		return opErr(ErrScanning, "正在整理照片库，请稍候")
	}
	if m.uploads > 0 {
		m.mu.Unlock()
		return opErr(ErrBusy, "正在上传照片，请稍候")
	}
	m.mu.Unlock()
	removed, err := m.store.RemoveLibrary(id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return opErr(store.ErrNotFound, "照片库不存在")
		}
		return err
	}
	for _, pid := range removed {
		m.store.RemoveCache(pid)
	}
	slog.Info("library removed from index", "id", id, "photos", len(removed))
	return nil
}

// ---- albums ----

func validateAlbumName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" {
		return "", opErr(ErrInvalid, "请填写相册名称")
	}
	if name == "." || name == ".." {
		return "", opErr(ErrInvalid, "相册名称无效")
	}
	if strings.HasPrefix(name, ".") {
		return "", opErr(ErrInvalid, "相册名称不能以点号开头")
	}
	if strings.HasSuffix(name, ".") {
		return "", opErr(ErrInvalid, "相册名称不能以点号结尾")
	}
	if len([]rune(name)) > 60 {
		return "", opErr(ErrInvalid, "相册名称不能超过 60 个字")
	}
	for _, r := range name {
		if r == '/' || r == '\\' || r == ':' || r == '*' || r == '?' || r == '"' || r == '<' || r == '>' || r == '|' || r == 0 || unicode.IsControl(r) {
			return "", opErr(ErrInvalid, "相册名称不能包含 / \\ : * ? \" < > | 等字符")
		}
	}
	return name, nil
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max])
}

// CreateAlbum creates a real folder inside the library root. A new album is
// literally a new folder, so it is visible to the scanner and to other apps.
func (m *Manager) CreateAlbum(libID, rawName string) (model.AlbumView, error) {
	name, err := validateAlbumName(rawName)
	if err != nil {
		return model.AlbumView{}, err
	}
	m.mu.Lock()
	if m.running {
		m.mu.Unlock()
		return model.AlbumView{}, opErr(ErrScanning, "正在整理照片库，请稍候")
	}
	if m.uploads > 0 {
		m.mu.Unlock()
		return model.AlbumView{}, opErr(ErrBusy, "正在上传照片，请稍候")
	}
	m.mu.Unlock()

	var lib model.Library
	var ok bool
	if strings.TrimSpace(libID) != "" {
		lib, ok = m.store.Library(libID)
	} else {
		lib, ok = m.store.DefaultLibrary()
	}
	if !ok {
		return model.AlbumView{}, opErr(ErrInvalid, "还没有照片库，请先在设置中添加照片库位置")
	}
	for _, a := range m.store.Albums() {
		if a.LibraryID == lib.ID && strings.EqualFold(a.Name, name) {
			return model.AlbumView{}, opErr(ErrConflict, "同名相册已存在")
		}
	}
	info, err := os.Stat(lib.Path)
	if err != nil || !info.IsDir() {
		return model.AlbumView{}, opErr(ErrInvalid, "照片库目录不可用：%s", lib.Path)
	}
	target := filepath.Join(lib.Path, name)
	if !store.IsPathInside(lib.Path, target) || target == filepath.Clean(lib.Path) {
		return model.AlbumView{}, opErr(ErrInvalid, "相册名称无效")
	}
	if _, err := os.Stat(target); err == nil {
		return model.AlbumView{}, opErr(ErrConflict, "同名文件夹已存在，请先整理照片库")
	}
	if err := os.Mkdir(target, 0o755); err != nil {
		if os.IsExist(err) {
			return model.AlbumView{}, opErr(ErrConflict, "同名文件夹已存在，请先整理照片库")
		}
		return model.AlbumView{}, opErr(ErrInvalid, "无法创建相册文件夹，请检查照片库的写入权限")
	}
	rec := model.AlbumRecord{
		ID:        store.AlbumID(lib.ID, name),
		LibraryID: lib.ID,
		Name:      name,
		Folder:    name,
		CreatedAt: time.Now().Unix(),
	}
	if err := m.store.AddAlbum(rec); err != nil {
		if errors.Is(err, store.ErrConflict) {
			return model.AlbumView{}, opErr(ErrConflict, "同名相册已存在")
		}
		return model.AlbumView{}, err
	}
	slog.Info("album created", "id", rec.ID, "name", rec.Name, "path", target)
	detail, err := m.store.AlbumDetail(rec.ID)
	if err != nil {
		return model.AlbumView{}, err
	}
	return detail.Album, nil
}

// RenameAlbum renames the album's folder inside the photo library and keeps
// the index, photo IDs and SSD caches in step. The photos themselves are not
// touched: it is a single directory rename on the mechanical disk.
func (m *Manager) RenameAlbum(albumID, rawName string) (model.AlbumView, error) {
	album, ok := m.store.GetAlbum(albumID)
	if !ok {
		return model.AlbumView{}, opErr(store.ErrNotFound, "相册不存在")
	}
	if album.Folder == "" {
		return model.AlbumView{}, opErr(ErrInvalid, "「散片」是照片库根目录里的照片，不属于任何文件夹，不能改名")
	}
	name, err := validateAlbumName(rawName)
	if err != nil {
		return model.AlbumView{}, err
	}
	if name == album.Folder {
		detail, err := m.store.AlbumDetail(album.ID)
		if err != nil {
			return model.AlbumView{}, err
		}
		return detail.Album, nil
	}

	m.mu.Lock()
	if m.running {
		m.mu.Unlock()
		return model.AlbumView{}, opErr(ErrScanning, "正在整理照片库，请稍候再改名")
	}
	if m.uploads > 0 {
		m.mu.Unlock()
		return model.AlbumView{}, opErr(ErrBusy, "正在上传照片，请稍候再改名")
	}
	// Count the rename as a write so scans and library edits wait for it, and
	// take the upload lock so no photo is written into a folder being renamed.
	m.uploads++
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		m.uploads--
		m.mu.Unlock()
	}()
	m.uploadMu.Lock()
	defer m.uploadMu.Unlock()

	lib, ok := m.store.Library(album.LibraryID)
	if !ok {
		return model.AlbumView{}, opErr(store.ErrNotFound, "照片库不存在")
	}
	for _, a := range m.store.Albums() {
		if a.LibraryID == lib.ID && a.ID != album.ID && strings.EqualFold(a.Name, name) {
			return model.AlbumView{}, opErr(ErrConflict, "同名相册已存在")
		}
	}
	root := filepath.Clean(lib.Path)
	src := filepath.Join(root, album.Folder)
	dst := filepath.Join(root, name)
	if !store.IsPathInside(root, src) || src == root || !store.IsPathInside(root, dst) || dst == root {
		return model.AlbumView{}, opErr(ErrInvalid, "相册名称无效")
	}
	if info, err := os.Stat(root); err != nil || !info.IsDir() {
		return model.AlbumView{}, opErr(ErrInvalid, "照片库目录不可用：%s", lib.Path)
	}
	if info, err := os.Stat(src); err != nil || !info.IsDir() {
		return model.AlbumView{}, opErr(ErrInvalid, "原相册文件夹不存在，可能已在外部改名或移动，请重新整理照片库")
	}
	if _, err := os.Lstat(dst); err == nil {
		return model.AlbumView{}, opErr(ErrConflict, "照片库中已存在同名文件夹")
	}
	if err := os.Rename(src, dst); err != nil {
		return model.AlbumView{}, opErr(ErrInvalid, "无法重命名相册文件夹，请检查照片库的写入权限")
	}
	view, err := m.store.RenameAlbum(album.ID, name)
	if err != nil {
		if rbErr := os.Rename(dst, src); rbErr != nil {
			slog.Error("album rename rollback failed", "from", dst, "to", src, "error", rbErr)
		}
		if errors.Is(err, store.ErrConflict) {
			return model.AlbumView{}, opErr(ErrConflict, "同名相册已存在")
		}
		return model.AlbumView{}, err
	}
	slog.Info("album renamed", "from", album.Name, "to", name, "id", view.ID, "photos", view.Count)
	return view, nil
}

// DeleteAlbum removes an album from the library. The folder is not erased: it
// is renamed into the library's hidden .mira-trash directory (same volume, so
// this is one cheap rename on the mechanical disk), then the index entries and
// SSD caches are dropped. Moving the folder back into the library root and
// organizing once restores the album, so a mis-click never destroys photos.
func (m *Manager) DeleteAlbum(albumID string) (model.AlbumDeleteResult, error) {
	album, ok := m.store.GetAlbum(albumID)
	if !ok {
		return model.AlbumDeleteResult{}, opErr(store.ErrNotFound, "相册不存在")
	}
	if album.Folder == "" {
		return model.AlbumDeleteResult{}, opErr(ErrInvalid, "「散片」是照片库根目录里的照片，不属于任何文件夹，不能删除")
	}

	m.mu.Lock()
	if m.running {
		m.mu.Unlock()
		return model.AlbumDeleteResult{}, opErr(ErrScanning, "正在整理照片库，请稍候再删除")
	}
	if m.uploads > 0 {
		m.mu.Unlock()
		return model.AlbumDeleteResult{}, opErr(ErrBusy, "正在上传照片，请稍候再删除")
	}
	// Count the delete as a write so scans and library edits wait for it, and
	// take the upload lock so nothing is written into a folder being removed.
	m.uploads++
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		m.uploads--
		m.mu.Unlock()
	}()
	m.uploadMu.Lock()
	defer m.uploadMu.Unlock()

	lib, ok := m.store.Library(album.LibraryID)
	if !ok {
		return model.AlbumDeleteResult{}, opErr(store.ErrNotFound, "照片库不存在")
	}
	root := filepath.Clean(lib.Path)
	src := filepath.Join(root, album.Folder)
	if !store.IsPathInside(root, src) || src == root || filepath.Dir(src) != root {
		return model.AlbumDeleteResult{}, opErr(ErrInvalid, "相册名称无效")
	}
	if info, err := os.Stat(root); err != nil || !info.IsDir() {
		return model.AlbumDeleteResult{}, opErr(ErrInvalid, "照片库目录不可用：%s", lib.Path)
	}
	if info, err := os.Stat(src); err != nil || !info.IsDir() {
		return model.AlbumDeleteResult{}, opErr(ErrInvalid, "相册文件夹不存在，可能已在外部改名或移动，请重新整理照片库")
	}

	trashRoot := filepath.Join(root, trashDirName)
	if err := os.MkdirAll(trashRoot, 0o755); err != nil {
		return model.AlbumDeleteResult{}, opErr(ErrInvalid, "无法创建回收目录，请检查照片库的写入权限")
	}
	// Timestamped destination so deleting two albums with the same name (or
	// the same album twice after a restore) never overwrites an older copy.
	base := album.Folder + "__" + time.Now().Format("20060102-150405")
	dst := filepath.Join(trashRoot, base)
	for i := 2; ; i++ {
		if _, err := os.Lstat(dst); err != nil {
			break
		}
		dst = filepath.Join(trashRoot, fmt.Sprintf("%s-%d", base, i))
	}
	if err := os.Rename(src, dst); err != nil {
		return model.AlbumDeleteResult{}, opErr(ErrInvalid, "无法删除相册文件夹，请检查照片库的写入权限")
	}
	removed, err := m.store.DeleteAlbum(album.ID)
	if err != nil {
		if rbErr := os.Rename(dst, src); rbErr != nil {
			slog.Error("album delete rollback failed", "from", dst, "to", src, "error", rbErr)
		}
		return model.AlbumDeleteResult{}, err
	}
	for _, pid := range removed {
		m.store.RemoveCache(pid)
	}
	rel, relErr := filepath.Rel(root, dst)
	if relErr != nil {
		rel = dst
	}
	res := model.AlbumDeleteResult{
		ID:     album.ID,
		Name:   album.Name,
		Photos: len(removed),
		Trash:  filepath.ToSlash(rel),
	}
	slog.Info("album deleted", "id", album.ID, "name", album.Name, "photos", len(removed), "trash", res.Trash)
	return res, nil
}

// ---- settings ----

func (m *Manager) UpdateSettings(st model.Settings) (model.Settings, error) {
	if st.WallIntervalSec < 120 || st.WallIntervalSec > 3600 {
		return model.Settings{}, opErr(ErrInvalid, "照片墙轮换间隔需在 2–60 分钟之间")
	}
	if st.Port < 0 || st.Port > 65535 {
		return model.Settings{}, opErr(ErrInvalid, "端口号需在 1–65535 之间")
	}
	if err := m.store.SetSettings(st); err != nil {
		return model.Settings{}, err
	}
	return m.store.Settings(), nil
}

// OriginalPath resolves the on-disk original for an explicit "view/download
// original" request. Normal browsing never calls this.
func (m *Manager) OriginalPath(p model.Photo) (string, error) {
	lib, ok := m.store.Library(p.LibraryID)
	if !ok {
		return "", store.ErrNotFound
	}
	abs := filepath.Join(lib.Path, filepath.FromSlash(p.RelPath))
	if !store.IsPathInside(lib.Path, abs) {
		return "", store.ErrNotFound
	}
	return abs, nil
}
