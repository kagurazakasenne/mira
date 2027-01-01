export interface Settings {
  wall_interval_sec: number;
  /** Effective access port (browser + Android app). */
  port?: number;
  /** Port the server process actually listens on. */
  listen_port?: number;
  /** True when listen_port === port (no Docker port mapping in between). */
  direct?: boolean;
  /** Only in PUT responses: the listener moved to the new port. */
  rebound?: boolean;
}

export interface Library {
  id: string;
  name: string;
  path: string;
  created_at: number;
  last_scan_at?: number;
  is_default?: boolean;
}

export interface PhotoCard {
  id: string;
  album_id: string;
  album_name: string;
  title: string;
  width: number;
  height: number;
  aspect: number;
  color: string;
  taken_at: number;
  taken_source: 'exif' | 'file' | string;
  location_name?: string;
  camera?: string;
}

export interface Place {
  key: string;
  name: string;
  region: string;
  lat: number;
  lon: number;
}

export interface PhotoDetail extends PhotoCard {
  library_id: string;
  library_name: string;
  file_name: string;
  camera_make?: string;
  camera_model?: string;
  lens?: string;
  aperture?: string;
  shutter?: string;
  iso?: number;
  focal_length?: string;
  lat?: number;
  lon?: number;
  altitude?: number;
  place?: Place;
  file_size: number;
  indexed_at: number;
}

export interface AlbumView {
  id: string;
  library_id: string;
  library_name: string;
  name: string;
  /** false for the loose-photo bucket ("散片"): it has no folder, so it cannot be renamed or deleted */
  renamable?: boolean;
  count: number;
  cover?: PhotoCard;
  covers: PhotoCard[];
  created_at: number;
  updated_at: number;
  year_min?: number;
  year_max?: number;
}

export interface AlbumDetail {
  album: AlbumView;
  photos: PhotoCard[];
}

export interface AlbumDeleteResult {
  id: string;
  name: string;
  photos: number;
  /** where the folder was parked, relative to the library root, e.g. ".mira-trash/京都的秋天__20261231-210500" */
  trash: string;
}

export interface MonthGroup {
  key: string;
  month: number;
  count: number;
  photos: PhotoCard[];
}

export interface YearGroup {
  year: number;
  count: number;
  months: MonthGroup[];
}

export interface TimelineView {
  years: YearGroup[];
  total: number;
}

export interface LocationView {
  key: string;
  name: string;
  region: string;
  lat: number;
  lon: number;
  count: number;
  cover?: PhotoCard;
  last_at?: number;
}

export interface LocationDetail extends LocationView {
  photos: PhotoCard[];
}

export interface ScanJob {
  id: string;
  library_ids: string[];
  library_names?: string[];
  phase: 'walking' | 'indexing' | 'saving' | 'done' | 'canceled' | 'error' | string;
  total: number;
  processed: number;
  added: number;
  updated: number;
  removed: number;
  skipped: number;
  failed: number;
  current?: string;
  errors?: string[];
  running: boolean;
  started_at: number;
  finished_at?: number;
}

export interface CacheStats {
  thumb_bytes: number;
  preview_bytes: number;
  total_bytes: number;
  files: number;
  index_bytes: number;
}

export interface Overview {
  name: string;
  version: string;
  photo_count: number;
  album_count: number;
  location_count: number;
  year_count: number;
  libraries: Library[];
  settings: Settings;
  scan?: ScanJob | null;
  active_viewers: number;
  cache: CacheStats;
  data_dir: string;
  scanning: boolean;
}

export interface Health {
  ok: boolean;
  version: string;
  photos: number;
  albums: number;
  scanning: boolean;
  active_viewers: number;
}

export interface WallPayload {
  items: PhotoCard[];
  interval: number;
}

export interface AddLibraryResponse {
  library: Library;
  scan: ScanJob | null;
}
