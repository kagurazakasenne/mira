package api

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"mira/internal/model"
)

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	photos, albums := s.store.Totals()
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":             true,
		"name":           s.cfg.ServerName,
		"version":        s.cfg.Version,
		"photos":         photos,
		"albums":         albums,
		"scanning":       s.mgr.IsScanning(),
		"active_viewers": s.mgr.ActiveWallViewers(),
	})
}

func (s *Server) handleOverview(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.overview())
}

func (s *Server) handleAlbums(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.store.Albums())
}

func (s *Server) handleCreateAlbum(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name      string `json:"name"`
		LibraryID string `json:"library_id"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式不正确")
		return
	}
	album, err := s.mgr.CreateAlbum(req.LibraryID, req.Name)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, album)
}

func (s *Server) handleAlbumDetail(w http.ResponseWriter, r *http.Request) {
	detail, err := s.store.AlbumDetail(r.PathValue("id"))
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (s *Server) handleRenameAlbum(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式不正确")
		return
	}
	album, err := s.mgr.RenameAlbum(r.PathValue("id"), req.Name)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, album)
}

func (s *Server) handleDeleteAlbum(w http.ResponseWriter, r *http.Request) {
	res, err := s.mgr.DeleteAlbum(r.PathValue("id"))
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleUpload(w http.ResponseWriter, r *http.Request) {
	// A stalled client must not hold the upload lock forever: bound how long the
	// body may take to arrive, then clear the deadline so the connection can be
	// reused for keep-alive requests.
	rc := http.NewResponseController(w)
	_ = rc.SetReadDeadline(time.Now().Add(30 * time.Minute))
	defer func() { _ = rc.SetReadDeadline(time.Time{}) }()
	name := r.URL.Query().Get("name")
	detail, err := s.mgr.UploadPhoto(r.PathValue("id"), name, r.Body, r.ContentLength)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, detail)
}

func (s *Server) handleTimeline(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.store.Timeline())
}

func (s *Server) handleLocations(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.store.Locations())
}

func (s *Server) handleLocationDetail(w http.ResponseWriter, r *http.Request) {
	detail, err := s.store.LocationDetail(r.PathValue("key"))
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (s *Server) handlePhotoDetail(w http.ResponseWriter, r *http.Request) {
	detail, err := s.store.PhotoDetail(r.PathValue("id"))
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (s *Server) handlePhotoThumb(w http.ResponseWriter, r *http.Request) {
	s.serveCachedPhoto(w, r, false)
}

func (s *Server) handlePhotoPreview(w http.ResponseWriter, r *http.Request) {
	s.serveCachedPhoto(w, r, true)
}

func (s *Server) serveCachedPhoto(w http.ResponseWriter, r *http.Request, preview bool) {
	p, ok := s.store.Photo(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "照片不存在")
		return
	}
	path := s.store.ThumbPath(p.ID)
	if preview {
		path = s.store.PreviewPath(p.ID)
	}
	if info, err := os.Stat(path); err != nil || info.IsDir() {
		writeError(w, http.StatusNotFound, "预览缓存不存在，请重新整理照片库")
		return
	}
	serveFile(w, r, path, "", time.Unix(p.IndexedAt, 0), "image/jpeg", "public, max-age=31536000, immutable", false)
}

// handlePhotoOriginal is the only photo endpoint that reads the mechanical
// disk during normal operation. It is called only by an explicit user action.
func (s *Server) handlePhotoOriginal(w http.ResponseWriter, r *http.Request) {
	p, ok := s.store.Photo(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "照片不存在")
		return
	}
	abs, err := s.mgr.OriginalPath(p)
	if err != nil {
		writeError(w, http.StatusNotFound, "照片库不可用")
		return
	}
	if info, err := os.Stat(abs); err != nil || info.IsDir() {
		writeError(w, http.StatusNotFound, "原图不在线，可能照片库目录未挂载")
		return
	}
	ctype := mime.TypeByExtension(strings.ToLower(filepath.Ext(abs)))
	if ctype == "" {
		ctype = "application/octet-stream"
	}
	download := r.URL.Query().Get("download") == "1"
	serveFile(w, r, abs, p.FileName, time.Unix(0, p.ModTime), ctype, "no-store", download)
}

func (s *Server) handleWall(w http.ResponseWriter, r *http.Request) {
	n, _ := strconv.Atoi(r.URL.Query().Get("count"))
	if n <= 0 {
		n = 8
	}
	if n > 24 {
		n = 24
	}
	var exclude []string
	if raw := strings.TrimSpace(r.URL.Query().Get("exclude")); raw != "" {
		for _, id := range strings.Split(raw, ",") {
			if id = strings.TrimSpace(id); id != "" {
				exclude = append(exclude, id)
			}
		}
	}
	writeJSON(w, http.StatusOK, model.WallPayload{
		Items:    s.store.WallBatch(n, exclude),
		Interval: s.store.Settings().WallIntervalSec,
	})
}

func (s *Server) handleLibraries(w http.ResponseWriter, r *http.Request) {
	libs := s.store.Libraries()
	if libs == nil {
		libs = []model.Library{}
	}
	writeJSON(w, http.StatusOK, libs)
}

func (s *Server) handleAddLibrary(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
		Path string `json:"path"`
		Scan *bool  `json:"scan"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式不正确")
		return
	}
	scan := true
	if req.Scan != nil {
		scan = *req.Scan
	}
	lib, job, err := s.mgr.AddLibrary(req.Name, req.Path, scan)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"library": lib, "scan": job})
}

func (s *Server) handleRemoveLibrary(w http.ResponseWriter, r *http.Request) {
	if err := s.mgr.RemoveLibrary(r.PathValue("id")); err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleScanStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"scan": s.mgr.ScanStatus()})
}

func (s *Server) handleStartScan(w http.ResponseWriter, r *http.Request) {
	var req struct {
		LibraryID string `json:"library_id"`
	}
	if r.Body != nil {
		if err := decodeJSON(w, r, &req); err != nil && !errors.Is(err, io.EOF) {
			writeError(w, http.StatusBadRequest, "请求格式不正确")
			return
		}
	}
	var ids []string
	if strings.TrimSpace(req.LibraryID) != "" {
		ids = []string{strings.TrimSpace(req.LibraryID)}
	}
	job, err := s.mgr.StartScan(ids)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"scan": job})
}

func (s *Server) handleCancelScan(w http.ResponseWriter, r *http.Request) {
	if err := s.mgr.CancelScan(); err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.store.Settings())
}

func (s *Server) handlePutSettings(w http.ResponseWriter, r *http.Request) {
	var st model.Settings
	if err := decodeJSON(w, r, &st); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式不正确")
		return
	}
	updated, err := s.mgr.UpdateSettings(st)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}
