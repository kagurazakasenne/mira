package model

// Settings are persisted server-side so every browser shares the same wall rhythm.
type Settings struct {
	WallIntervalSec int `json:"wall_interval_sec"`
	// Port is the access port browsers and the Android app use to reach Mira.
	// 0 means "not overridden" and falls back to MIRA_DISCOVERY_HTTP_PORT / PORT.
	Port int `json:"port,omitempty"`

	// Computed by the API for the settings UI; never persisted. Pointers keep
	// `false` visible in JSON responses while staying omitted in index.json.
	ListenPort int   `json:"listen_port,omitempty"`
	Direct     *bool `json:"direct,omitempty"`
	Rebound    *bool `json:"rebound,omitempty"`
}

type Library struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Path       string `json:"path"`
	CreatedAt  int64  `json:"created_at"`
	LastScanAt int64  `json:"last_scan_at,omitempty"`
	IsDefault  bool   `json:"is_default,omitempty"`
}

// AlbumRecord is the durable part of an album. Counts and covers are derived
// from photos at query time, so empty folders (new albums) can be represented.
type AlbumRecord struct {
	ID        string `json:"id"`
	LibraryID string `json:"library_id"`
	Name      string `json:"name"`
	Folder    string `json:"folder"` // top-level folder relative to library root; "" = loose photos
	CreatedAt int64  `json:"created_at"`
}

type Place struct {
	Key    string  `json:"key"`
	Name   string  `json:"name"`
	Region string  `json:"region"`
	Lat    float64 `json:"lat"`
	Lon    float64 `json:"lon"`
}

type Photo struct {
	ID          string   `json:"id"`
	LibraryID   string   `json:"library_id"`
	RelPath     string   `json:"rel_path"`
	AlbumID     string   `json:"album_id"`
	FileName    string   `json:"file_name"`
	Title       string   `json:"title"`
	Width       int      `json:"width"`
	Height      int      `json:"height"`
	Aspect      float64  `json:"aspect"`
	Size        int64    `json:"size"`
	ModTime     int64    `json:"mtime"`
	TakenAt     int64    `json:"taken_at"`
	TakenSource string   `json:"taken_source"` // exif | file
	CameraMake  string   `json:"camera_make,omitempty"`
	CameraModel string   `json:"camera_model,omitempty"`
	Lens        string   `json:"lens,omitempty"`
	Aperture    string   `json:"aperture,omitempty"`
	Shutter     string   `json:"shutter,omitempty"`
	ISO         int      `json:"iso,omitempty"`
	FocalLength string   `json:"focal_length,omitempty"`
	Lat         *float64 `json:"lat,omitempty"`
	Lon         *float64 `json:"lon,omitempty"`
	Altitude    *float64 `json:"altitude,omitempty"`
	Place       *Place   `json:"place,omitempty"`
	Color       string   `json:"color"`
	IndexedAt   int64    `json:"indexed_at"`
}

// PhotoCard is the compact shape used by every grid and by the photo wall.
type PhotoCard struct {
	ID           string  `json:"id"`
	AlbumID      string  `json:"album_id"`
	AlbumName    string  `json:"album_name"`
	Title        string  `json:"title"`
	Width        int     `json:"width"`
	Height       int     `json:"height"`
	Aspect       float64 `json:"aspect"`
	Color        string  `json:"color"`
	TakenAt      int64   `json:"taken_at"`
	TakenSource  string  `json:"taken_source"`
	LocationName string  `json:"location_name,omitempty"`
	Camera       string  `json:"camera,omitempty"`
}

type PhotoDetail struct {
	PhotoCard
	LibraryID   string   `json:"library_id"`
	LibraryName string   `json:"library_name"`
	FileName    string   `json:"file_name"`
	CameraMake  string   `json:"camera_make,omitempty"`
	CameraModel string   `json:"camera_model,omitempty"`
	Lens        string   `json:"lens,omitempty"`
	Aperture    string   `json:"aperture,omitempty"`
	Shutter     string   `json:"shutter,omitempty"`
	ISO         int      `json:"iso,omitempty"`
	FocalLength string   `json:"focal_length,omitempty"`
	Lat         *float64 `json:"lat,omitempty"`
	Lon         *float64 `json:"lon,omitempty"`
	Altitude    *float64 `json:"altitude,omitempty"`
	Place       *Place   `json:"place,omitempty"`
	FileSize    int64    `json:"file_size"`
	IndexedAt   int64    `json:"indexed_at"`
}

type AlbumView struct {
	ID          string      `json:"id"`
	LibraryID   string      `json:"library_id"`
	LibraryName string      `json:"library_name"`
	Name        string      `json:"name"`
	Renamable   bool        `json:"renamable"` // false for the loose-photo bucket ("散片"), which has no folder
	Count       int         `json:"count"`
	Cover       *PhotoCard  `json:"cover,omitempty"`
	Covers      []PhotoCard `json:"covers"`
	CreatedAt   int64       `json:"created_at"`
	UpdatedAt   int64       `json:"updated_at"`
	YearMin     int         `json:"year_min,omitempty"`
	YearMax     int         `json:"year_max,omitempty"`
}

type AlbumDetail struct {
	Album  AlbumView   `json:"album"`
	Photos []PhotoCard `json:"photos"`
}

// AlbumDeleteResult reports what DELETE /api/albums/{id} did: how many photos
// left the index and where the folder now lives (relative to the library root).
type AlbumDeleteResult struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Photos int    `json:"photos"`
	Trash  string `json:"trash"`
}

type MonthGroup struct {
	Key    string      `json:"key"` // YYYY-MM
	Month  int         `json:"month"`
	Count  int         `json:"count"`
	Photos []PhotoCard `json:"photos"`
}

type YearGroup struct {
	Year   int          `json:"year"`
	Count  int          `json:"count"`
	Months []MonthGroup `json:"months"`
}

type TimelineView struct {
	Years []YearGroup `json:"years"`
	Total int         `json:"total"`
}

type LocationView struct {
	Key    string     `json:"key"`
	Name   string     `json:"name"`
	Region string     `json:"region"`
	Lat    float64    `json:"lat"`
	Lon    float64    `json:"lon"`
	Count  int        `json:"count"`
	Cover  *PhotoCard `json:"cover,omitempty"`
	LastAt int64      `json:"last_at,omitempty"`
}

type LocationDetail struct {
	LocationView
	Photos []PhotoCard `json:"photos"`
}

type ScanJob struct {
	ID           string   `json:"id"`
	LibraryIDs   []string `json:"library_ids"`
	LibraryNames []string `json:"library_names,omitempty"`
	Phase        string   `json:"phase"` // walking | indexing | saving | done | canceled | error
	Total        int      `json:"total"`
	Processed    int      `json:"processed"`
	Added        int      `json:"added"`
	Updated      int      `json:"updated"`
	Removed      int      `json:"removed"`
	Skipped      int      `json:"skipped"`
	Failed       int      `json:"failed"`
	Current      string   `json:"current,omitempty"`
	Errors       []string `json:"errors,omitempty"`
	Running      bool     `json:"running"`
	StartedAt    int64    `json:"started_at"`
	FinishedAt   int64    `json:"finished_at,omitempty"`
}

// State is the complete on-disk index (SSD only).
type State struct {
	Version     int                    `json:"version"`
	Initialized bool                   `json:"initialized"`
	Libraries   []Library              `json:"libraries"`
	Albums      map[string]AlbumRecord `json:"albums"`
	Photos      map[string]Photo       `json:"photos"`
	Settings    Settings               `json:"settings"`
	LastJob     *ScanJob               `json:"last_job,omitempty"`
	UpdatedAt   int64                  `json:"updated_at"`
}

type CacheStats struct {
	ThumbBytes   int64 `json:"thumb_bytes"`
	PreviewBytes int64 `json:"preview_bytes"`
	TotalBytes   int64 `json:"total_bytes"`
	Files        int   `json:"files"`
	IndexBytes   int64 `json:"index_bytes"`
}

type Overview struct {
	Name          string     `json:"name"`
	Version       string     `json:"version"`
	PhotoCount    int        `json:"photo_count"`
	AlbumCount    int        `json:"album_count"`
	LocationCount int        `json:"location_count"`
	YearCount     int        `json:"year_count"`
	Libraries     []Library  `json:"libraries"`
	Settings      Settings   `json:"settings"`
	Scan          *ScanJob   `json:"scan,omitempty"`
	ActiveViewers int64      `json:"active_viewers"`
	Cache         CacheStats `json:"cache"`
	DataDir       string     `json:"data_dir"`
	Scanning      bool       `json:"scanning"`
}

type WallPayload struct {
	Items    []PhotoCard `json:"items"`
	Interval int         `json:"interval"`
}
