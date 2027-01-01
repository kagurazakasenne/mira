import type {
  AddLibraryResponse,
  AlbumDeleteResult,
  AlbumDetail,
  AlbumView,
  Health,
  LocationDetail,
  LocationView,
  Overview,
  PhotoDetail,
  ScanJob,
  Settings,
  TimelineView,
  WallPayload,
} from './types';

export class ApiError extends Error {
  status: number;
  constructor(message: string, status: number) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
  }
}

async function request<T>(url: string, init?: RequestInit): Promise<T> {
  let res: Response;
  try {
    res = await fetch(url, {
      ...init,
      headers: {
        ...(init?.body ? { 'Content-Type': 'application/json' } : {}),
        ...(init?.headers || {}),
      },
    });
  } catch {
    throw new ApiError('无法连接到 Mira 服务，请检查网络或容器状态', 0);
  }
  let data: unknown = null;
  const text = await res.text();
  if (text) {
    try {
      data = JSON.parse(text);
    } catch {
      data = null;
    }
  }
  if (!res.ok) {
    const msg =
      data && typeof data === 'object' && 'error' in data && typeof (data as { error: unknown }).error === 'string'
        ? (data as { error: string }).error
        : `请求失败（${res.status}）`;
    throw new ApiError(msg, res.status);
  }
  return data as T;
}

export const photoThumb = (id: string) => `/api/photos/${encodeURIComponent(id)}/thumb`;
export const photoPreview = (id: string) => `/api/photos/${encodeURIComponent(id)}/preview`;
export const photoOriginal = (id: string, download = false) =>
  `/api/photos/${encodeURIComponent(id)}/original${download ? '?download=1' : ''}`;

export interface UploadOptions {
  onProgress?: (loaded: number, total: number) => void;
  signal?: AbortSignal;
}

export function uploadPhoto(albumId: string, file: File, opts: UploadOptions = {}): Promise<PhotoDetail> {
  return new Promise((resolve, reject) => {
    if (opts.signal?.aborted) {
      reject(new DOMException('Aborted', 'AbortError'));
      return;
    }
    const xhr = new XMLHttpRequest();
    xhr.open('POST', `/api/albums/${encodeURIComponent(albumId)}/upload?name=${encodeURIComponent(file.name)}`);
    xhr.setRequestHeader('Content-Type', file.type || 'application/octet-stream');
    xhr.responseType = 'text';

    const onAbort = () => xhr.abort();
    opts.signal?.addEventListener('abort', onAbort, { once: true });
    const cleanup = () => opts.signal?.removeEventListener('abort', onAbort);

    xhr.upload.onprogress = (e) => {
      if (e.lengthComputable && opts.onProgress) opts.onProgress(e.loaded, e.total);
    };
    xhr.onload = () => {
      cleanup();
      let data: unknown = null;
      try {
        data = JSON.parse(xhr.responseText);
      } catch {
        data = null;
      }
      if (xhr.status >= 200 && xhr.status < 300 && data) {
        resolve(data as PhotoDetail);
      } else {
        const msg =
          data && typeof data === 'object' && 'error' in data && typeof (data as { error: unknown }).error === 'string'
            ? (data as { error: string }).error
            : `上传失败（${xhr.status}）`;
        reject(new ApiError(msg, xhr.status));
      }
    };
    xhr.onerror = () => {
      cleanup();
      reject(new ApiError('网络错误，上传失败', 0));
    };
    xhr.onabort = () => {
      cleanup();
      reject(new DOMException('Aborted', 'AbortError'));
    };
    xhr.send(file);
  });
}

export const api = {
  overview: () => request<Overview>('/api/overview'),
  health: () => request<Health>('/api/health'),
  albums: () => request<AlbumView[]>('/api/albums'),
  album: (id: string) => request<AlbumDetail>(`/api/albums/${encodeURIComponent(id)}`),
  createAlbum: (name: string, libraryId?: string) =>
    request<AlbumView>('/api/albums', {
      method: 'POST',
      body: JSON.stringify({ name, library_id: libraryId || '' }),
    }),
  renameAlbum: (id: string, name: string) =>
    request<AlbumView>(`/api/albums/${encodeURIComponent(id)}`, {
      method: 'PATCH',
      body: JSON.stringify({ name }),
    }),
  deleteAlbum: (id: string) =>
    request<AlbumDeleteResult>(`/api/albums/${encodeURIComponent(id)}`, { method: 'DELETE' }),
  timeline: () => request<TimelineView>('/api/timeline'),
  locations: () => request<LocationView[]>('/api/locations'),
  location: (key: string) => request<LocationDetail>(`/api/locations/${encodeURIComponent(key)}`),
  photo: (id: string) => request<PhotoDetail>(`/api/photos/${encodeURIComponent(id)}`),
  wall: (count = 8, exclude: string[] = []) =>
    request<WallPayload>(`/api/wall?count=${count}${exclude.length ? `&exclude=${encodeURIComponent(exclude.join(','))}` : ''}`),
  addLibrary: (path: string, name: string, scan = false) =>
    request<AddLibraryResponse>('/api/libraries', {
      method: 'POST',
      body: JSON.stringify({ path, name, scan }),
    }),
  removeLibrary: (id: string) =>
    request<{ ok: boolean }>(`/api/libraries/${encodeURIComponent(id)}`, { method: 'DELETE' }),
  scanStatus: () => request<{ scan: ScanJob | null }>('/api/scan'),
  startScan: (libraryId?: string) =>
    request<{ scan: ScanJob }>('/api/scan', {
      method: 'POST',
      body: JSON.stringify(libraryId ? { library_id: libraryId } : {}),
    }),
  cancelScan: () => request<{ ok: boolean }>('/api/scan/cancel', { method: 'POST', body: '{}' }),
  updateSettings: (settings: Settings) =>
    request<Settings>('/api/settings', { method: 'PUT', body: JSON.stringify(settings) }),
};
