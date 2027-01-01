package api

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"

	"mira/internal/config"
	"mira/internal/library"
	"mira/internal/model"
	"mira/internal/store"
	"mira/internal/web"
)

const csp = "default-src 'self'; img-src 'self' data: blob:; style-src 'self' 'unsafe-inline'; script-src 'self'; connect-src 'self' ws: wss:; font-src 'self'; base-uri 'self'; frame-ancestors 'self'"

type Server struct {
	cfg   config.Config
	store *store.Store
	mgr   *library.Manager

	portMu     sync.Mutex
	publicPort int // port clients (browser, Android discovery) should use
	listenPort int // port this process actually listens on
	rebind     func(port int) error
	onPort     func(port int)
}

func New(cfg config.Config, st *store.Store, mgr *library.Manager) *Server {
	listen, err := strconv.Atoi(strings.TrimSpace(cfg.Port))
	if err != nil || listen < 1 || listen > 65535 {
		listen = 8080
	}
	public := listen
	if p, err := strconv.Atoi(strings.TrimSpace(cfg.DiscoveryHTTPPort)); err == nil && p >= 1 && p <= 65535 {
		public = p
	}
	// A port saved from the settings page wins over the environment.
	if saved := st.Settings().Port; saved >= 1 && saved <= 65535 {
		public = saved
	}
	return &Server{cfg: cfg, store: st, mgr: mgr, publicPort: public, listenPort: listen}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/overview", s.handleOverview)
	mux.HandleFunc("GET /api/albums", s.handleAlbums)
	mux.HandleFunc("POST /api/albums", s.handleCreateAlbum)
	mux.HandleFunc("GET /api/albums/{id}", s.handleAlbumDetail)
	mux.HandleFunc("PATCH /api/albums/{id}", s.handleRenameAlbum)
	mux.HandleFunc("DELETE /api/albums/{id}", s.handleDeleteAlbum)
	mux.HandleFunc("POST /api/albums/{id}/upload", s.handleUpload)
	mux.HandleFunc("GET /api/timeline", s.handleTimeline)
	mux.HandleFunc("GET /api/locations", s.handleLocations)
	mux.HandleFunc("GET /api/locations/{key}", s.handleLocationDetail)
	mux.HandleFunc("GET /api/photos/{id}", s.handlePhotoDetail)
	mux.HandleFunc("GET /api/photos/{id}/thumb", s.handlePhotoThumb)
	mux.HandleFunc("GET /api/photos/{id}/preview", s.handlePhotoPreview)
	mux.HandleFunc("GET /api/photos/{id}/original", s.handlePhotoOriginal)
	mux.HandleFunc("GET /api/wall", s.handleWall)
	mux.HandleFunc("GET /api/wall/live", s.handleWallLive)
	mux.HandleFunc("GET /api/libraries", s.handleLibraries)
	mux.HandleFunc("POST /api/libraries", s.handleAddLibrary)
	mux.HandleFunc("DELETE /api/libraries/{id}", s.handleRemoveLibrary)
	mux.HandleFunc("GET /api/scan", s.handleScanStatus)
	mux.HandleFunc("POST /api/scan", s.handleStartScan)
	mux.HandleFunc("POST /api/scan/cancel", s.handleCancelScan)
	mux.HandleFunc("GET /api/settings", s.handleGetSettings)
	mux.HandleFunc("PUT /api/settings", s.handlePutSettings)
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "接口不存在")
	})
	mux.Handle("/", s.spaHandler())

	return s.middleware(mux)
}

func (s *Server) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				slog.Error("http panic", "path", r.URL.Path, "panic", rec)
				writeError(w, http.StatusInternalServerError, "服务器内部错误")
			}
		}()
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("X-Frame-Options", "SAMEORIGIN")
		h.Set("Content-Security-Policy", csp)
		next.ServeHTTP(w, r)
	})
}

func (s *Server) spaHandler() http.Handler {
	dist := web.Dist()
	files := http.FileServer(http.FS(dist))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			writeError(w, http.StatusMethodNotAllowed, "不支持的请求方法")
			return
		}
		clean := path.Clean("/" + r.URL.Path)
		name := strings.TrimPrefix(clean, "/")
		if name == "" {
			name = "index.html"
		}
		if f, err := dist.Open(name); err == nil {
			_ = f.Close()
			if strings.HasPrefix(name, "assets/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			} else {
				w.Header().Set("Cache-Control", "no-cache")
			}
			files.ServeHTTP(w, r)
			return
		}
		// A missing hashed asset is a real 404, not the app shell.
		if strings.HasPrefix(name, "assets/") {
			writeError(w, http.StatusNotFound, "文件不存在")
			return
		}
		// SPA route: serve the app shell without changing the URL.
		index, err := dist.Open("index.html")
		if err != nil {
			http.Error(w, "frontend not built", http.StatusInternalServerError)
			return
		}
		_ = index.Close()
		w.Header().Set("Cache-Control", "no-cache")
		r2 := r.Clone(r.Context())
		r2.URL.Path = "/"
		files.ServeHTTP(w, r2)
	})
}

// ---- helpers ----

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if v == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Warn("write json", "error", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	if r.Body == nil {
		return errors.New("empty body")
	}
	body := http.MaxBytesReader(w, r.Body, 64<<10)
	defer body.Close()
	dec := json.NewDecoder(body)
	if err := dec.Decode(dst); err != nil {
		return err
	}
	return nil
}

func (s *Server) fail(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	msg := "服务器内部错误"
	switch {
	case errors.Is(err, library.ErrScanning), errors.Is(err, library.ErrBusy):
		status = http.StatusConflict
	case errors.Is(err, library.ErrInvalid), errors.Is(err, store.ErrInvalid):
		status = http.StatusBadRequest
	case errors.Is(err, library.ErrConflict), errors.Is(err, store.ErrConflict):
		status = http.StatusConflict
	case errors.Is(err, store.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, library.ErrTooLarge):
		status = http.StatusRequestEntityTooLarge
	case errors.Is(err, io.ErrUnexpectedEOF):
		status = http.StatusBadRequest
	}
	var op *library.OpError
	if errors.As(err, &op) {
		msg = op.Msg
	} else {
		switch status {
		case http.StatusNotFound:
			msg = "内容不存在或已被移除"
		case http.StatusBadRequest:
			msg = "请求参数不正确"
		case http.StatusConflict:
			msg = "当前状态不允许这个操作，请稍后再试"
		case http.StatusRequestEntityTooLarge:
			msg = "文件过大"
		case http.StatusInternalServerError:
			slog.Error("request failed", "error", err)
		}
	}
	writeError(w, status, msg)
}

func serveFile(w http.ResponseWriter, r *http.Request, absPath, name string, modTime time.Time, contentType, cacheControl string, download bool) {
	f, err := os.Open(absPath)
	if err != nil {
		writeError(w, http.StatusNotFound, "文件不存在")
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || info.IsDir() {
		writeError(w, http.StatusNotFound, "文件不存在")
		return
	}
	if contentType != "" {
		w.Header().Set("Content-Type", contentType)
	}
	if cacheControl != "" {
		w.Header().Set("Cache-Control", cacheControl)
	}
	if download {
		w.Header().Set("Content-Disposition", "attachment; filename*=UTF-8''"+urlPathEscape(name))
	}
	http.ServeContent(w, r, name, modTime, f)
}

func urlPathEscape(s string) string {
	// Keep it dependency-free: percent-encode everything except RFC 3986 unreserved.
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_' || c == '.' || c == '~' {
			b.WriteByte(c)
		} else {
			b.WriteByte('%')
			b.WriteByte(hex[c>>4])
			b.WriteByte(hex[c&0x0f])
		}
	}
	return b.String()
}

func (s *Server) overview() model.Overview {
	photos, albums, locations, years := s.store.Counts()
	scan := s.mgr.ScanStatus()
	return model.Overview{
		Name:          "Mira",
		Version:       s.cfg.Version,
		PhotoCount:    photos,
		AlbumCount:    albums,
		LocationCount: locations,
		YearCount:     years,
		Libraries:     s.store.Libraries(),
		Settings:      s.settingsView(s.store.Settings()),
		Scan:          scan,
		ActiveViewers: s.mgr.ActiveWallViewers(),
		Cache:         s.store.CacheStats(),
		DataDir:       s.cfg.DataDir,
		Scanning:      s.mgr.IsScanning(),
	}
}
