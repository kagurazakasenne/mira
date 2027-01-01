import { useCallback, useEffect, useRef, useState, type PointerEvent as ReactPointerEvent } from 'react';
import {
  Camera,
  ChevronLeft,
  ChevronRight,
  Download,
  Expand,
  ImageOff,
  Info,
  Loader2,
  MapPin,
  X,
} from 'lucide-react';
import { api, photoOriginal, photoPreview } from '../api';
import { useToast } from '../context/ToastContext';
import { Portal } from './Portal';
import { formatCoords, formatDateParts } from '../lib/format';
import type { PhotoCard, PhotoDetail } from '../types';

interface LightboxProps {
  photos: PhotoCard[];
  index: number;
  onIndexChange: (index: number) => void;
  onClose: () => void;
  contextLabel?: string;
}

interface DragState {
  active: boolean;
  pointerId: number;
  startX: number;
  startY: number;
  lastX: number;
  lastT: number;
  vx: number;
  axis: '' | 'x' | 'y';
}

export function Lightbox({ photos, index, onIndexChange, onClose, contextLabel }: LightboxProps) {
  const photo = photos[index];
  const toast = useToast();
  const [detail, setDetail] = useState<PhotoDetail | null>(null);
  const [showInfo, setShowInfo] = useState<boolean>(() => {
    try {
      return localStorage.getItem('mira-preview-info') !== '0';
    } catch {
      return true;
    }
  });
  const [useOriginal, setUseOriginal] = useState(false);
  const [origLoading, setOrigLoading] = useState(false);
  const [imgLoaded, setImgLoaded] = useState(false);
  const [imgError, setImgError] = useState(false);
  const [dragX, setDragX] = useState(0);
  const [dragging, setDragging] = useState(false);
  const imgRef = useRef<HTMLImageElement | null>(null);
  const closeRef = useRef<HTMLButtonElement | null>(null);
  const stageRef = useRef<HTMLDivElement | null>(null);
  const drag = useRef<DragState>({ active: false, pointerId: -1, startX: 0, startY: 0, lastX: 0, lastT: 0, vx: 0, axis: '' });

  const hasPrev = index > 0;
  const hasNext = index < photos.length - 1;

  const go = useCallback(
    (delta: number) => {
      const next = index + delta;
      if (next >= 0 && next < photos.length) onIndexChange(next);
    },
    [index, photos.length, onIndexChange],
  );

  const toggleInfo = useCallback(() => {
    setShowInfo((v) => {
      const next = !v;
      try {
        localStorage.setItem('mira-preview-info', next ? '1' : '0');
      } catch {
        /* ignore */
      }
      return next;
    });
  }, []);

  // Fetch full metadata (SSD index only) and preload the two neighbours.
  useEffect(() => {
    if (!photo) return undefined;
    let alive = true;
    setDetail(null);
    setUseOriginal(false);
    setOrigLoading(false);
    setImgLoaded(false);
    setImgError(false);
    setDragX(0);
    drag.current.active = false;
    api
      .photo(photo.id)
      .then((d) => {
        if (alive) setDetail(d);
      })
      .catch(() => {
        /* summary data still renders the card */
      });
    for (const delta of [-1, 1]) {
      const neighbor = photos[index + delta];
      if (neighbor) {
        const img = new Image();
        img.src = photoPreview(neighbor.id);
      }
    }
    return () => {
      alive = false;
    };
  }, [photo?.id, index, photos]);

  // Lock page scroll while the viewer is open and focus the close button.
  useEffect(() => {
    const prev = document.body.style.overflow;
    document.body.style.overflow = 'hidden';
    closeRef.current?.focus({ preventScroll: true });
    return () => {
      document.body.style.overflow = prev;
    };
  }, []);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault();
        onClose();
      } else if (e.key === 'ArrowLeft') {
        e.preventDefault();
        go(-1);
      } else if (e.key === 'ArrowRight') {
        e.preventDefault();
        go(1);
      } else if (e.key === 'i' || e.key === 'I') {
        e.preventDefault();
        toggleInfo();
      }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [go, onClose, toggleInfo]);

  const imgSrc = photo ? (useOriginal ? photoOriginal(photo.id) : photoPreview(photo.id)) : '';
  useEffect(() => {
    setImgLoaded(false);
    setImgError(false);
    if (imgRef.current?.complete && imgRef.current.naturalWidth > 0) setImgLoaded(true);
  }, [imgSrc]);

  if (!photo) return null;

  const date = formatDateParts(photo.taken_at);
  const locationName = detail?.place?.name || photo.location_name || '未记录地点';
  const region = detail?.place?.region || (photo.location_name ? '' : '照片中没有 GPS 信息');
  const coords =
    detail?.lat !== undefined && detail?.lon !== undefined && detail.lat !== null && detail.lon !== null
      ? formatCoords(detail.lat, detail.lon)
      : '';
  const camera = detail?.camera || photo.camera || '';
  const specs = [
    detail?.focal_length || '',
    detail?.aperture || '',
    detail?.shutter || '',
    detail?.iso ? `ISO ${detail.iso}` : '',
  ].filter(Boolean);
  const cameraSub = specs.length > 0 ? specs.join(' · ') : detail?.lens || '';

  const toggleOriginal = () => {
    if (origLoading) return;
    if (useOriginal) {
      setUseOriginal(false);
      setOrigLoading(false);
      setImgLoaded(false);
      setImgError(false);
    } else {
      setUseOriginal(true);
      setOrigLoading(true);
      setImgLoaded(false);
      setImgError(false);
    }
  };

  const onImgLoad = () => {
    setImgLoaded(true);
    setOrigLoading(false);
  };
  const onImgError = () => {
    if (useOriginal) {
      setUseOriginal(false);
      setOrigLoading(false);
      setImgLoaded(false);
      setImgError(false);
      toast('原图读取失败，已切回预览图（机械盘可能休眠或目录未挂载）', 'error');
    } else {
      setImgLoaded(false);
      setImgError(true);
    }
  };

  const onPointerDown = (e: ReactPointerEvent<HTMLDivElement>) => {
    if (e.pointerType === 'mouse') return;
    if ((e.target as HTMLElement).closest('button, a')) return;
    drag.current = {
      active: true,
      pointerId: e.pointerId,
      startX: e.clientX,
      startY: e.clientY,
      lastX: e.clientX,
      lastT: performance.now(),
      vx: 0,
      axis: '',
    };
  };
  const onPointerMove = (e: ReactPointerEvent<HTMLDivElement>) => {
    const d = drag.current;
    if (!d.active || e.pointerId !== d.pointerId) return;
    const dx = e.clientX - d.startX;
    const dy = e.clientY - d.startY;
    if (!d.axis) {
      if (Math.abs(dx) < 8 && Math.abs(dy) < 8) return;
      d.axis = Math.abs(dx) > Math.abs(dy) ? 'x' : 'y';
      if (d.axis === 'x') {
        try {
          stageRef.current?.setPointerCapture(e.pointerId);
        } catch {
          /* ignore */
        }
        setDragging(true);
      } else {
        d.active = false;
        return;
      }
    }
    if (d.axis !== 'x') return;
    const now = performance.now();
    const dt = now - d.lastT;
    if (dt > 0) {
      d.vx = (e.clientX - d.lastX) / dt;
      d.lastX = e.clientX;
      d.lastT = now;
    }
    let px = dx;
    if ((dx > 0 && !hasPrev) || (dx < 0 && !hasNext)) px = dx * 0.28;
    setDragX(px);
  };
  const endDrag = (e: ReactPointerEvent<HTMLDivElement>) => {
    const d = drag.current;
    if (!d.active || e.pointerId !== d.pointerId) return;
    d.active = false;
    const dx = e.clientX - d.startX;
    const vx = d.vx;
    setDragging(false);
    setDragX(0);
    if (d.axis === 'x' && (Math.abs(dx) > 64 || Math.abs(vx) > 0.55)) {
      if (dx < 0) go(1);
      else go(-1);
    }
  };

  return (
    <Portal>
    <div className="lightbox" role="dialog" aria-modal="true" aria-label={`照片预览：${photo.title}`}>
      <div className="lb-top">
        <div className="lb-top__left">
          <button ref={closeRef} type="button" className="lb-btn lb-btn--glass" onClick={onClose} aria-label="关闭预览" title="关闭 (Esc)">
            <X size={19} strokeWidth={2} />
          </button>
          {contextLabel && <span className="lb-context">{contextLabel}</span>}
        </div>
        <div className="lb-counter" aria-live="polite">
          <strong>{index + 1}</strong>
          <span>/ {photos.length}</span>
        </div>
        <div className="lb-top__right">
          <button
            type="button"
            className={`lb-btn lb-btn--glass${showInfo ? ' is-active' : ''}`}
            onClick={toggleInfo}
            aria-label={showInfo ? '隐藏照片信息' : '显示照片信息'}
            aria-pressed={showInfo}
            title={showInfo ? '隐藏信息 (I)' : '显示信息 (I)'}
          >
            <Info size={18} strokeWidth={1.9} />
          </button>
          <button
            type="button"
            className={`lb-pill${useOriginal ? ' is-active' : ''}`}
            onClick={toggleOriginal}
            disabled={origLoading}
            aria-pressed={useOriginal}
            title={useOriginal ? '切回固态盘预览图' : '加载原图（仅此时读取机械盘）'}
          >
            {origLoading ? <Loader2 size={15} className="spin" /> : <Expand size={15} strokeWidth={2} />}
            <span>{origLoading ? '读取原图…' : useOriginal ? '预览图' : '原图'}</span>
          </button>
          <a
            className="lb-btn lb-btn--glass"
            href={photoOriginal(photo.id, true)}
            download
            aria-label="下载原图"
            title="下载原图（读取机械盘）"
          >
            <Download size={18} strokeWidth={1.9} />
          </a>
        </div>
      </div>

      <div
        ref={stageRef}
        className={`lb-stage${dragging ? ' is-dragging' : ''}${showInfo ? '' : ' lb-stage--wide'}`}
        onPointerDown={onPointerDown}
        onPointerMove={onPointerMove}
        onPointerUp={endDrag}
        onPointerCancel={endDrag}
      >
        <button
          type="button"
          className="lb-nav lb-nav--prev"
          onClick={() => go(-1)}
          disabled={!hasPrev}
          aria-label="上一张"
          title="上一张 (←)"
        >
          <ChevronLeft size={24} strokeWidth={2} />
        </button>

        {imgError ? (
          <div className="lb-error">
            <ImageOff size={28} strokeWidth={1.6} />
            <span>预览图加载失败，请重新整理照片库</span>
          </div>
        ) : (
          <img
            key={`${photo.id}-${useOriginal ? 'orig' : 'prev'}`}
            ref={imgRef}
            className={`lb-img${imgLoaded ? ' is-loaded' : ''}`}
            src={imgSrc}
            alt={photo.title}
            decoding="async"
            draggable={false}
            onLoad={onImgLoad}
            onError={onImgError}
            style={{
              backgroundColor: photo.color || '#111',
              transform: `translate3d(${dragX}px, 0, 0) scale(${dragging ? 0.985 : 1})`,
              opacity: imgLoaded ? Math.max(0.45, 1 - Math.abs(dragX) / 1000) : 0,
              transition: dragging
                ? 'none'
                : 'transform .36s cubic-bezier(.22,.8,.3,1), opacity .36s ease',
            }}
          />
        )}
        {!imgLoaded && !imgError && (
          <div className="lb-loader" aria-label="正在加载照片">
            <Loader2 size={24} className="spin" />
          </div>
        )}

        <button
          type="button"
          className="lb-nav lb-nav--next"
          onClick={() => go(1)}
          disabled={!hasNext}
          aria-label="下一张"
          title="下一张 (→)"
        >
          <ChevronRight size={24} strokeWidth={2} />
        </button>
      </div>

      {showInfo && (
        <div className="lb-caption-wrap">
          <div className="lb-caption">
            <div className="lb-caption__date">
              <span className="lb-caption__day">{date.day}</span>
              <div className="lb-caption__date-text">
                <span className="lb-caption__ym">
                  {date.year}年{date.month}月 · {date.weekday}
                </span>
                <span className="lb-caption__time">
                  {date.time}
                  {photo.taken_source === 'file' && <em>文件时间</em>}
                </span>
              </div>
            </div>

            <span className="lb-caption__divider" aria-hidden="true" />

            <div className="lb-caption__block">
              <div className="lb-caption__row">
                <MapPin size={15} strokeWidth={1.9} />
                <span className="lb-caption__value">{locationName}</span>
                {region && <span className="lb-caption__sub">{region}</span>}
              </div>
              <div className="lb-caption__detail">{coords || '照片里没有 GPS 坐标'}</div>
            </div>

            <span className="lb-caption__divider" aria-hidden="true" />

            <div className="lb-caption__block" title={detail?.lens || undefined}>
              <div className="lb-caption__row">
                <Camera size={15} strokeWidth={1.9} />
                <span className="lb-caption__value">{camera || '未记录设备'}</span>
              </div>
              <div className="lb-caption__detail">{cameraSub || '无镜头参数'}</div>
            </div>
          </div>
        </div>
      )}
    </div>
    </Portal>
  );
}
