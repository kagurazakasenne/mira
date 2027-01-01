package store

import (
	"crypto/rand"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"mira/internal/model"
)

var (
	ErrNotFound = errors.New("not found")
	ErrConflict = errors.New("conflict")
	ErrInvalid  = errors.New("invalid")
)

// Store owns the SSD-backed index. All mutations are serialized; reads take a
// short read lock and return value copies, never internal pointers.
type Store struct {
	mu         sync.RWMutex
	state      model.State
	dataDir    string
	indexPath  string
	thumbDir   string
	previewDir string
}

func Open(dataDir, defaultName, defaultPath string, defaultWallInterval int) (*Store, error) {
	absData, err := filepath.Abs(dataDir)
	if err != nil {
		return nil, err
	}
	s := &Store{
		dataDir:    absData,
		indexPath:  filepath.Join(absData, "index.json"),
		thumbDir:   filepath.Join(absData, "cache", "thumb"),
		previewDir: filepath.Join(absData, "cache", "preview"),
	}
	for _, dir := range []string{s.dataDir, s.thumbDir, s.previewDir} {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return nil, fmt.Errorf("create %s: %w", dir, err)
		}
	}

	changed := false
	raw, err := os.ReadFile(s.indexPath)
	switch {
	case err == nil:
		if err := json.Unmarshal(raw, &s.state); err != nil {
			return nil, fmt.Errorf("parse %s: %w", s.indexPath, err)
		}
	case errors.Is(err, os.ErrNotExist):
		changed = true
	default:
		return nil, fmt.Errorf("read %s: %w", s.indexPath, err)
	}

	if s.state.Version == 0 {
		s.state.Version = 1
		changed = true
	}
	if s.state.Albums == nil {
		s.state.Albums = make(map[string]model.AlbumRecord)
	}
	if s.state.Photos == nil {
		s.state.Photos = make(map[string]model.Photo)
	}
	if s.state.Settings.WallIntervalSec <= 0 {
		s.state.Settings.WallIntervalSec = clampInt(defaultWallInterval, 120, 3600)
		changed = true
	}
	if s.state.LastJob != nil && s.state.LastJob.Running {
		s.state.LastJob.Running = false
		s.state.LastJob.Phase = "canceled"
		s.state.LastJob.FinishedAt = time.Now().Unix()
		changed = true
	}
	if !s.state.Initialized {
		s.state.Initialized = true
		if len(s.state.Libraries) == 0 {
			s.state.Libraries = append(s.state.Libraries, model.Library{
				ID:        NewLibraryID(),
				Name:      defaultName,
				Path:      filepath.Clean(defaultPath),
				CreatedAt: time.Now().Unix(),
				IsDefault: true,
			})
		}
		changed = true
	}
	if changed {
		s.mu.Lock()
		err = s.saveLocked()
		s.mu.Unlock()
		if err != nil {
			return nil, err
		}
	}
	return s, nil
}

func NewLibraryID() string {
	return "lib_" + randomHex(4)
}

func PhotoID(libID, relPath string) string {
	return hashID("ph", libID+"\x00"+relPath, 12)
}

func AlbumID(libID, folder string) string {
	return hashID("al", libID+"\x00"+folder, 10)
}

func hashID(prefix, value string, n int) string {
	sum := sha1.Sum([]byte(value))
	return prefix + hex.EncodeToString(sum[:])[:n]
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%x", time.Now().UnixNano())[:n*2]
	}
	return hex.EncodeToString(b)
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func (s *Store) ThumbPath(id string) string   { return filepath.Join(s.thumbDir, id+".jpg") }
func (s *Store) PreviewPath(id string) string { return filepath.Join(s.previewDir, id+".jpg") }

func (s *Store) RemoveCache(id string) {
	_ = os.Remove(s.ThumbPath(id))
	_ = os.Remove(s.PreviewPath(id))
}

func (s *Store) Save() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.saveLocked()
}

func (s *Store) saveLocked() error {
	s.state.UpdatedAt = time.Now().Unix()
	raw, err := json.Marshal(&s.state)
	if err != nil {
		return fmt.Errorf("encode index: %w", err)
	}
	tmp, err := os.CreateTemp(s.dataDir, ".index-*.tmp")
	if err != nil {
		return fmt.Errorf("create index temp: %w", err)
	}
	name := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(name)
		}
	}()
	if _, err := tmp.Write(raw); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write index: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("sync index: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close index: %w", err)
	}
	if err := os.Chmod(name, 0o640); err != nil {
		return fmt.Errorf("chmod index: %w", err)
	}
	if err := os.Rename(name, s.indexPath); err != nil {
		return fmt.Errorf("replace index: %w", err)
	}
	cleanup = false
	return nil
}

// ---- libraries ----

func (s *Store) Libraries() []model.Library {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.Library, len(s.state.Libraries))
	copy(out, s.state.Libraries)
	return out
}

func (s *Store) Library(id string) (model.Library, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, l := range s.state.Libraries {
		if l.ID == id {
			return l, true
		}
	}
	return model.Library{}, false
}

func (s *Store) DefaultLibrary() (model.Library, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, l := range s.state.Libraries {
		if l.IsDefault {
			return l, true
		}
	}
	if len(s.state.Libraries) > 0 {
		return s.state.Libraries[0], true
	}
	return model.Library{}, false
}

func (s *Store) AddLibrary(lib model.Library) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, l := range s.state.Libraries {
		if l.Path == lib.Path {
			return ErrConflict
		}
	}
	if len(s.state.Libraries) == 0 {
		lib.IsDefault = true
	}
	s.state.Libraries = append(s.state.Libraries, lib)
	return s.saveLocked()
}

func (s *Store) SetLibraryScanTime(id string, ts int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.state.Libraries {
		if s.state.Libraries[i].ID == id {
			s.state.Libraries[i].LastScanAt = ts
			return
		}
	}
}

// RemoveLibrary drops the library, its albums and its photo index entries. It
// returns the removed photo IDs so the caller can delete their SSD caches. It
// never touches the photo files themselves.
func (s *Store) RemoveLibrary(id string) ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	idx := -1
	for i, l := range s.state.Libraries {
		if l.ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return nil, ErrNotFound
	}
	removedLib := s.state.Libraries[idx]
	s.state.Libraries = append(s.state.Libraries[:idx], s.state.Libraries[idx+1:]...)
	if removedLib.IsDefault && len(s.state.Libraries) > 0 {
		s.state.Libraries[0].IsDefault = true
	}
	var removed []string
	for pid, p := range s.state.Photos {
		if p.LibraryID == id {
			removed = append(removed, pid)
			delete(s.state.Photos, pid)
		}
	}
	for aid, a := range s.state.Albums {
		if a.LibraryID == id {
			delete(s.state.Albums, aid)
		}
	}
	if err := s.saveLocked(); err != nil {
		return removed, err
	}
	return removed, nil
}

// ---- albums ----

func (s *Store) GetAlbum(id string) (model.AlbumRecord, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a, ok := s.state.Albums[id]
	return a, ok
}

// EnsureAlbum registers a folder as an album if it is not known yet. Existing
// records keep their original CreatedAt. Caller is responsible for Save().
func (s *Store) EnsureAlbum(libID, folder, name string, createdAt int64) model.AlbumRecord {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := AlbumID(libID, folder)
	if a, ok := s.state.Albums[id]; ok {
		if a.Name != name && folder != "" {
			a.Name = name
			s.state.Albums[id] = a
		}
		return a
	}
	if createdAt <= 0 {
		createdAt = time.Now().Unix()
	}
	a := model.AlbumRecord{ID: id, LibraryID: libID, Name: name, Folder: folder, CreatedAt: createdAt}
	s.state.Albums[id] = a
	return a
}

func (s *Store) AddAlbum(rec model.AlbumRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.state.Albums[rec.ID]; ok {
		return ErrConflict
	}
	s.state.Albums[rec.ID] = rec
	return s.saveLocked()
}

// PruneAlbums removes albums of one library that were not seen during a scan
// and no longer contain any indexed photos.
func (s *Store) PruneAlbums(libID string, seenFolders map[string]bool) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	counts := make(map[string]int)
	for _, p := range s.state.Photos {
		if p.LibraryID == libID {
			counts[p.AlbumID]++
		}
	}
	var removed []string
	for aid, a := range s.state.Albums {
		if a.LibraryID != libID {
			continue
		}
		if a.Folder == "" {
			if counts[aid] == 0 {
				delete(s.state.Albums, aid)
				removed = append(removed, aid)
			}
			continue
		}
		if !seenFolders[a.Folder] && counts[aid] == 0 {
			delete(s.state.Albums, aid)
			removed = append(removed, aid)
		}
	}
	return removed
}

// RenameAlbum re-points an album at a new folder name. The caller renames the
// real folder on disk first; this derives the new album/photo IDs (they are
// hashes of the relative path), moves the SSD caches to match and persists the
// index in one atomic save. If the save fails the in-memory state is restored.
func (s *Store) RenameAlbum(oldID, newFolder string) (model.AlbumView, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.state.Albums[oldID]
	if !ok {
		return model.AlbumView{}, ErrNotFound
	}
	if rec.Folder == "" || newFolder == "" {
		return model.AlbumView{}, ErrInvalid
	}
	newAlbumID := AlbumID(rec.LibraryID, newFolder)
	if _, exists := s.state.Albums[newAlbumID]; exists && newAlbumID != oldID {
		return model.AlbumView{}, ErrConflict
	}

	prefix := rec.Folder + "/"
	type moved struct{ from, to string }
	moves := make([]moved, 0, 16)
	photos := make(map[string]model.Photo, len(s.state.Photos))
	for id, p := range s.state.Photos {
		if p.AlbumID != oldID {
			photos[id] = p
			continue
		}
		if !strings.HasPrefix(p.RelPath, prefix) {
			return model.AlbumView{}, ErrInvalid
		}
		newRel := newFolder + "/" + strings.TrimPrefix(p.RelPath, prefix)
		newID := PhotoID(p.LibraryID, newRel)
		if newID != id {
			moves = append(moves, moved{from: id, to: newID})
		}
		p.ID = newID
		p.RelPath = newRel
		p.AlbumID = newAlbumID
		photos[newID] = p
	}

	albums := make(map[string]model.AlbumRecord, len(s.state.Albums))
	for id, a := range s.state.Albums {
		if id != oldID {
			albums[id] = a
		}
	}
	newRec := rec
	newRec.ID = newAlbumID
	newRec.Name = newFolder
	newRec.Folder = newFolder
	albums[newAlbumID] = newRec

	// Rename the SSD caches so renamed photos keep their thumbnails. A failed
	// rename only drops the stale file; the next scan regenerates it.
	for _, m := range moves {
		for _, pair := range [][2]string{
			{s.ThumbPath(m.from), s.ThumbPath(m.to)},
			{s.PreviewPath(m.from), s.PreviewPath(m.to)},
		} {
			if err := os.Rename(pair[0], pair[1]); err != nil && !errors.Is(err, os.ErrNotExist) {
				_ = os.Remove(pair[0])
			}
		}
	}

	oldPhotos, oldAlbums := s.state.Photos, s.state.Albums
	s.state.Photos, s.state.Albums = photos, albums
	if err := s.saveLocked(); err != nil {
		s.state.Photos, s.state.Albums = oldPhotos, oldAlbums
		for _, m := range moves {
			_ = os.Rename(s.ThumbPath(m.to), s.ThumbPath(m.from))
			_ = os.Rename(s.PreviewPath(m.to), s.PreviewPath(m.from))
		}
		return model.AlbumView{}, err
	}

	ps := make([]model.Photo, 0, len(moves))
	for _, p := range photos {
		if p.AlbumID == newAlbumID {
			ps = append(ps, p)
		}
	}
	return s.albumViewLocked(newRec, ps, s.libraryNamesLocked()), nil
}

// DeleteAlbum drops an album and its photo index entries after the caller has
// moved the folder out of the library. It returns the removed photo IDs so the
// caller can drop their SSD caches, and restores the in-memory state if the
// index cannot be saved. Like RenameAlbum it refuses the loose-photo bucket.
func (s *Store) DeleteAlbum(id string) ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.state.Albums[id]
	if !ok {
		return nil, ErrNotFound
	}
	if rec.Folder == "" {
		return nil, ErrInvalid
	}
	photos := make(map[string]model.Photo, len(s.state.Photos))
	removed := make([]string, 0, 16)
	for pid, p := range s.state.Photos {
		if p.AlbumID == id {
			removed = append(removed, pid)
			continue
		}
		photos[pid] = p
	}
	albums := make(map[string]model.AlbumRecord, len(s.state.Albums))
	for aid, a := range s.state.Albums {
		if aid != id {
			albums[aid] = a
		}
	}
	oldPhotos, oldAlbums := s.state.Photos, s.state.Albums
	s.state.Photos, s.state.Albums = photos, albums
	if err := s.saveLocked(); err != nil {
		s.state.Photos, s.state.Albums = oldPhotos, oldAlbums
		return nil, err
	}
	sort.Strings(removed)
	return removed, nil
}

// ---- photos ----

func (s *Store) Photo(id string) (model.Photo, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.state.Photos[id]
	return p, ok
}

func (s *Store) UpsertPhoto(p model.Photo) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.Photos[p.ID] = p
}

func (s *Store) DeletePhoto(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.state.Photos, id)
}

func (s *Store) PhotosOfLibrary(libID string) []model.Photo {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.Photo, 0, 64)
	for _, p := range s.state.Photos {
		if p.LibraryID == libID {
			out = append(out, p)
		}
	}
	return out
}

// ---- settings & last scan job ----

func (s *Store) Settings() model.Settings {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state.Settings
}

func (s *Store) SetSettings(st model.Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	st.WallIntervalSec = clampInt(st.WallIntervalSec, 120, 3600)
	if st.Port < 0 || st.Port > 65535 {
		st.Port = 0
	}
	// Response-only fields must never leak into index.json.
	st.ListenPort, st.Direct, st.Rebound = 0, nil, nil
	s.state.Settings = st
	return s.saveLocked()
}

func (s *Store) LastJob() *model.ScanJob {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.state.LastJob == nil {
		return nil
	}
	cp := *s.state.LastJob
	cp.LibraryIDs = append([]string(nil), cp.LibraryIDs...)
	cp.LibraryNames = append([]string(nil), cp.LibraryNames...)
	cp.Errors = append([]string(nil), cp.Errors...)
	return &cp
}

func (s *Store) SetLastJob(job *model.ScanJob) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if job == nil {
		s.state.LastJob = nil
		return
	}
	cp := *job
	cp.LibraryIDs = append([]string(nil), job.LibraryIDs...)
	cp.LibraryNames = append([]string(nil), job.LibraryNames...)
	cp.Errors = append([]string(nil), job.Errors...)
	s.state.LastJob = &cp
}

// IsPathInside reports whether target is inside (or equal to) root.
func IsPathInside(root, target string) bool {
	r, err1 := filepath.Abs(root)
	t, err2 := filepath.Abs(target)
	if err1 != nil || err2 != nil {
		return false
	}
	rel, err := filepath.Rel(r, t)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}
