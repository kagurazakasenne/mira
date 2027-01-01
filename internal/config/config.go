package config

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Config holds process-wide settings. Everything can be overridden with env vars.
type Config struct {
	Version            string
	Port               string
	DataDir            string
	PhotosDir          string
	DefaultLibraryName string
	ThumbSize          int
	PreviewSize        int
	JPEGQuality        int
	ScanWorkers        int
	WallIntervalSec    int
	MaxUploadMB        int64
	MaxImageMB         int64

	// LAN discovery for the Android app (UDP probe -> JSON announce).
	ServerName        string
	DiscoveryEnabled  bool
	DiscoveryPort     int
	DiscoveryHTTPPort string
}

func Load() Config {
	dataDir := absPath(env("DATA_DIR", "/data"))
	photosDir := absPath(env("PHOTOS_DIR", "/photos"))
	libName := strings.TrimSpace(env("DEFAULT_LIBRARY_NAME", "我的照片"))
	if libName == "" {
		libName = "我的照片"
	}
	port := env("PORT", "8080")
	hostname, _ := os.Hostname()
	serverName := strings.TrimSpace(env("MIRA_SERVER_NAME", hostname))
	if serverName == "" {
		serverName = "Mira"
	}
	return Config{
		Version:            env("MIRA_VERSION", "1.0.0"),
		Port:               port,
		DataDir:            dataDir,
		PhotosDir:          photosDir,
		DefaultLibraryName: libName,
		ThumbSize:          clampInt(envInt("THUMB_SIZE", 640), 160, 1600),
		PreviewSize:        clampInt(envInt("PREVIEW_SIZE", 1600), 480, 4096),
		JPEGQuality:        clampInt(envInt("JPEG_QUALITY", 82), 40, 95),
		ScanWorkers:        clampInt(envInt("SCAN_WORKERS", 2), 1, 4),
		WallIntervalSec:    clampInt(envInt("WALL_INTERVAL_SEC", 120), 120, 3600),
		MaxUploadMB:        int64(clampInt(envInt("MAX_UPLOAD_MB", 100), 1, 1024)),
		MaxImageMB:         int64(clampInt(envInt("MAX_IMAGE_MB", 150), 1, 1024)),

		ServerName: serverName,
		// Enabled unless explicitly switched off with MIRA_DISCOVERY=0.
		DiscoveryEnabled: env("MIRA_DISCOVERY", "1") != "0",
		DiscoveryPort:    clampInt(envInt("MIRA_DISCOVERY_PORT", 47899), 1, 65535),
		// The port the app should use for HTTP. Defaults to PORT; behind a
		// Docker port mapping (8686:8080) set MIRA_DISCOVERY_HTTP_PORT=8686.
		DiscoveryHTTPPort: env("MIRA_DISCOVERY_HTTP_PORT", port),
	}
}

func env(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	v, err := strconv.Atoi(strings.TrimSpace(os.Getenv(key)))
	if err != nil {
		return fallback
	}
	return v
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

func absPath(p string) string {
	if a, err := filepath.Abs(p); err == nil {
		return filepath.Clean(a)
	}
	return filepath.Clean(p)
}
