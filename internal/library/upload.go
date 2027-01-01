package library

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"mira/internal/media"
	"mira/internal/model"
	"mira/internal/store"
)

// UploadPhoto streams one file into an existing album folder, generates SSD
// caches, and adds it to the index immediately (no rescan needed).
func (m *Manager) UploadPhoto(albumID, rawName string, body io.Reader, contentLength int64) (model.PhotoDetail, error) {
	album, ok := m.store.GetAlbum(albumID)
	if !ok {
		return model.PhotoDetail{}, opErr(store.ErrNotFound, "相册不存在")
	}
	lib, ok := m.store.Library(album.LibraryID)
	if !ok {
		return model.PhotoDetail{}, opErr(store.ErrNotFound, "照片库不存在")
	}
	filename, err := sanitizeUploadName(rawName)
	if err != nil {
		return model.PhotoDetail{}, err
	}

	m.mu.Lock()
	if m.running {
		m.mu.Unlock()
		return model.PhotoDetail{}, opErr(ErrScanning, "正在整理照片库，请稍候再上传")
	}
	m.uploads++
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		m.uploads--
		m.mu.Unlock()
	}()

	// Serialize uploads: one write stream at a time keeps the HDD quiet and avoids
	// duplicate-name races. Browser uploads are sequential anyway.
	m.uploadMu.Lock()
	defer m.uploadMu.Unlock()

	maxBytes := m.cfg.MaxUploadMB * 1024 * 1024
	if contentLength > maxBytes {
		return model.PhotoDetail{}, opErr(ErrTooLarge, "文件超过单张 %d MB 上限", m.cfg.MaxUploadMB)
	}
	root := filepath.Clean(lib.Path)
	targetDir := root
	if album.Folder != "" {
		targetDir = filepath.Join(root, album.Folder)
		if !store.IsPathInside(root, targetDir) {
			return model.PhotoDetail{}, opErr(ErrInvalid, "相册路径无效")
		}
	}
	if info, err := os.Stat(root); err != nil || !info.IsDir() {
		return model.PhotoDetail{}, opErr(ErrInvalid, "照片库目录不可用：%s", lib.Path)
	}
	if info, err := os.Stat(targetDir); err != nil || !info.IsDir() {
		return model.PhotoDetail{}, opErr(ErrInvalid, "相册文件夹不存在，请重新整理照片库")
	}

	tmp, err := os.CreateTemp(targetDir, ".mira-upload-*.tmp")
	if err != nil {
		return model.PhotoDetail{}, opErr(ErrInvalid, "无法写入照片库，请检查目录写入权限")
	}
	tmpName := tmp.Name()
	cleanupTmp := true
	defer func() {
		if cleanupTmp {
			_ = os.Remove(tmpName)
		}
	}()
	written, copyErr := io.Copy(tmp, io.LimitReader(body, maxBytes+1))
	if copyErr != nil {
		_ = tmp.Close()
		return model.PhotoDetail{}, copyErr
	}
	if written > maxBytes {
		_ = tmp.Close()
		return model.PhotoDetail{}, opErr(ErrTooLarge, "文件超过单张 %d MB 上限", m.cfg.MaxUploadMB)
	}
	if written == 0 {
		_ = tmp.Close()
		return model.PhotoDetail{}, opErr(ErrInvalid, "文件内容为空")
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return model.PhotoDetail{}, fmt.Errorf("sync upload: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return model.PhotoDetail{}, fmt.Errorf("close upload: %w", err)
	}
	_ = os.Chmod(tmpName, 0o644)

	// Pick a non-colliding final name, then derive the stable photo ID from it.
	finalName := uniqueFileName(targetDir, filename)
	rel := finalName
	if album.Folder != "" {
		rel = album.Folder + "/" + finalName
	}
	photoID := store.PhotoID(lib.ID, rel)
	thumbPath := m.store.ThumbPath(photoID)
	previewPath := m.store.PreviewPath(photoID)

	md := media.ReadMetadata(tmpName)
	rendered, err := media.ProcessImage(tmpName, thumbPath, previewPath, m.cfg.ThumbSize, m.cfg.PreviewSize, m.cfg.JPEGQuality)
	if err != nil {
		m.store.RemoveCache(photoID)
		var tooLarge *media.TooLargeError
		if errors.As(err, &tooLarge) {
			return model.PhotoDetail{}, opErr(ErrTooLarge, "%s，无法生成预览", tooLarge.Error())
		}
		return model.PhotoDetail{}, opErr(ErrInvalid, "无法识别为有效图片：%s", filename)
	}
	finalPath := filepath.Join(targetDir, finalName)
	if _, err := os.Lstat(finalPath); err == nil {
		// Extremely unlikely race with an external writer: pick another name.
		finalName = uniqueFileName(targetDir, filename)
		rel = finalName
		if album.Folder != "" {
			rel = album.Folder + "/" + finalName
		}
		photoID = store.PhotoID(lib.ID, rel)
		_ = os.Rename(thumbPath, m.store.ThumbPath(photoID))
		_ = os.Rename(previewPath, m.store.PreviewPath(photoID))
		finalPath = filepath.Join(targetDir, finalName)
	}
	if err := os.Rename(tmpName, finalPath); err != nil {
		m.store.RemoveCache(photoID)
		return model.PhotoDetail{}, opErr(ErrInvalid, "保存照片失败，请检查目录写入权限")
	}
	cleanupTmp = false

	ext := filepath.Ext(finalName)
	now := time.Now()
	fileMtime := now.UnixNano()
	if fi, err := os.Stat(finalPath); err == nil {
		fileMtime = fi.ModTime().UnixNano()
	}
	takenAt := now.Unix()
	takenSource := "file"
	if md.HasTakenAt && md.TakenAt.Unix() > 0 {
		takenAt = md.TakenAt.Unix()
		takenSource = "exif"
	}
	p := model.Photo{
		ID:          photoID,
		LibraryID:   lib.ID,
		RelPath:     rel,
		AlbumID:     album.ID,
		FileName:    finalName,
		Title:       strings.TrimSuffix(finalName, ext),
		Width:       rendered.Width,
		Height:      rendered.Height,
		Aspect:      float64(rendered.Width) / float64(rendered.Height),
		Size:        written,
		ModTime:     fileMtime,
		TakenAt:     takenAt,
		TakenSource: takenSource,
		CameraMake:  md.Make,
		CameraModel: md.Model,
		Lens:        md.Lens,
		Aperture:    md.Aperture,
		Shutter:     md.Shutter,
		ISO:         md.ISO,
		FocalLength: md.Focal,
		Lat:         md.Lat,
		Lon:         md.Lon,
		Altitude:    md.Altitude,
		Color:       rendered.Color,
		IndexedAt:   now.Unix(),
	}
	if md.Lat != nil && md.Lon != nil {
		p.Place = media.ResolvePlace(*md.Lat, *md.Lon)
	}
	m.store.UpsertPhoto(p)
	if err := m.store.Save(); err != nil {
		slog.Error("save index after upload", "error", err)
	}
	slog.Info("photo uploaded", "album", album.Name, "file", finalName, "bytes", written)
	detail, err := m.store.PhotoDetail(photoID)
	if err != nil {
		return model.PhotoDetail{}, err
	}
	return detail, nil
}

func sanitizeUploadName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	name = strings.ReplaceAll(name, "\\", "/")
	name = path.Base(name)
	name = strings.Map(func(r rune) rune {
		if r == 0 || unicode.IsControl(r) {
			return -1
		}
		return r
	}, name)
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == ".." || strings.HasPrefix(name, ".") {
		return "", opErr(ErrInvalid, "文件名无效")
	}
	ext := strings.ToLower(filepath.Ext(name))
	if !media.SupportedExts[ext] {
		return "", opErr(ErrInvalid, "不支持的图片格式：%s", ext)
	}
	base := strings.TrimSuffix(name, filepath.Ext(name))
	base = strings.TrimSpace(base)
	if base == "" {
		base = "photo"
	}
	base = truncateRunes(base, 120)
	extLen := len([]rune(filepath.Ext(name)))
	if extLen > 12 {
		return "", opErr(ErrInvalid, "文件扩展名无效")
	}
	return base + filepath.Ext(name), nil
}

func uniqueFileName(dir, name string) string {
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	candidate := name
	for i := 2; i < 10000; i++ {
		if _, err := os.Lstat(filepath.Join(dir, candidate)); os.IsNotExist(err) {
			return candidate
		}
		candidate = fmt.Sprintf("%s (%d)%s", base, i, ext)
	}
	return fmt.Sprintf("%s (%d)%s", base, time.Now().UnixNano(), ext)
}
