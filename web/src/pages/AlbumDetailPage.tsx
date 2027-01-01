import { useCallback, useEffect, useRef, useState, type DragEvent } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import { AlertCircle, ChevronLeft, FolderPlus, ImagePlus, RefreshCw, Upload } from 'lucide-react';
import { api } from '../api';
import { AlbumMenu } from '../components/AlbumMenu';
import { DeleteAlbumModal } from '../components/DeleteAlbumModal';
import { Lightbox } from '../components/Lightbox';
import { PhotoGrid } from '../components/PhotoGrid';
import { Portal } from '../components/Portal';
import { RenameAlbumModal } from '../components/RenameAlbumModal';
import { UploadModal } from '../components/UploadModal';
import { errorMessage, useAppData } from '../context/AppDataContext';
import { formatYearRange } from '../lib/format';
import type { AlbumDetail, PhotoCard } from '../types';

interface LightboxState {
  photos: PhotoCard[];
  index: number;
}

export function AlbumDetailPage() {
  const { id = '' } = useParams();
  const navigate = useNavigate();
  const { overview, generation, refresh } = useAppData();
  const [detail, setDetail] = useState<AlbumDetail | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [uploadOpen, setUploadOpen] = useState(false);
  const [renameOpen, setRenameOpen] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [dropFiles, setDropFiles] = useState<File[]>([]);
  const [dragOver, setDragOver] = useState(false);
  const [lightbox, setLightbox] = useState<LightboxState | null>(null);
  const dragDepth = useRef(0);

  const load = useCallback(async () => {
    try {
      const data = await api.album(id);
      setDetail(data);
      setError(null);
    } catch (err) {
      setError(errorMessage(err, '无法加载相册'));
    } finally {
      setLoading(false);
    }
  }, [id]);

  useEffect(() => {
    setLoading(true);
    setDetail(null);
    setError(null);
    setLightbox(null);
    void load();
  }, [load, generation]);

  useEffect(() => {
    window.scrollTo({ top: 0 });
  }, [id]);

  const openUpload = (files: File[] = []) => {
    setDropFiles(files);
    setUploadOpen(true);
  };

  const closeUpload = () => {
    setUploadOpen(false);
    setDropFiles([]);
    void load();
    void refresh();
  };

  const onDragEnter = (e: DragEvent<HTMLDivElement>) => {
    if (!e.dataTransfer.types.includes('Files') || uploadOpen) return;
    e.preventDefault();
    dragDepth.current += 1;
    setDragOver(true);
  };
  const onDragOver = (e: DragEvent<HTMLDivElement>) => {
    if (!e.dataTransfer.types.includes('Files') || uploadOpen) return;
    e.preventDefault();
  };
  const onDragLeave = (e: DragEvent<HTMLDivElement>) => {
    if (!e.dataTransfer.types.includes('Files') || uploadOpen) return;
    e.preventDefault();
    dragDepth.current = Math.max(0, dragDepth.current - 1);
    if (dragDepth.current === 0) setDragOver(false);
  };
  const onDrop = (e: DragEvent<HTMLDivElement>) => {
    if (!e.dataTransfer.types.includes('Files') || uploadOpen) return;
    e.preventDefault();
    dragDepth.current = 0;
    setDragOver(false);
    const files = Array.from(e.dataTransfer.files || []);
    if (files.length > 0) openUpload(files);
  };

  if (loading) {
    return (
      <div className="page">
        <div className="skeleton skeleton--line skeleton--short" style={{ width: 110, marginBottom: 22 }} />
        <div className="skeleton skeleton--title" style={{ width: '42%', marginBottom: 12 }} />
        <div className="skeleton skeleton--line" style={{ width: '28%', marginBottom: 30 }} />
        <div className="photo-grid">
          {Array.from({ length: 15 }).map((_, i) => (
            <div key={i} className="skeleton photo-cell-skeleton" />
          ))}
        </div>
      </div>
    );
  }

  if (error || !detail) {
    return (
      <div className="page">
        <Link to="/albums" className="back-link">
          <ChevronLeft size={16} />
          全部相册
        </Link>
        <div className="state-card" style={{ marginTop: 24 }}>
          <div className="state-card__icon state-card__icon--error">
            <AlertCircle size={24} />
          </div>
          <h2>这个相册打不开</h2>
          <p>{error || '相册可能已被移除，或照片库还没有整理。'}</p>
          <div className="state-card__actions">
            <button type="button" className="btn btn--secondary" onClick={() => void load()}>
              <RefreshCw size={15} />
              重试
            </button>
            <button type="button" className="btn btn--primary" onClick={() => navigate('/albums')}>
              返回相册
            </button>
          </div>
        </div>
      </div>
    );
  }

  const { album, photos } = detail;
  const libraries = overview?.libraries || [];
  const range = formatYearRange(album.year_min, album.year_max);
  const meta: string[] = [];
  meta.push(album.count > 0 ? `${album.count} 张照片` : '空相册');
  if (range) meta.push(range);
  if (libraries.length > 1 && album.library_name) meta.push(album.library_name);

  return (
    <div className="page album-page" onDragEnter={onDragEnter} onDragOver={onDragOver} onDragLeave={onDragLeave} onDrop={onDrop}>
      <Link to="/albums" className="back-link">
        <ChevronLeft size={16} />
        全部相册
      </Link>

      <div className="page-head album-head">
        <div className="album-head__text">
          <div className="page-eyebrow">相册</div>
          <div className="album-title-row">
            <h1 className="page-title album-title">{album.name}</h1>
            {album.renamable !== false && (
              <AlbumMenu
                album={album}
                className="album-title__menu"
                triggerClassName="icon-btn icon-btn--sm"
                onRename={() => setRenameOpen(true)}
                onDelete={() => setDeleteOpen(true)}
              />
            )}
          </div>
          <p className="page-desc">{meta.join(' · ')}</p>
        </div>
        <div className="page-head__actions">
          <button type="button" className="btn btn--primary" onClick={() => openUpload([])}>
            <Upload size={16} strokeWidth={2} />
            添加照片
          </button>
        </div>
      </div>

      {photos.length === 0 ? (
        <div
          className={`album-empty${dragOver ? ' is-dragover' : ''}`}
          onClick={() => openUpload([])}
          role="button"
          tabIndex={0}
          onKeyDown={(e) => {
            if (e.key === 'Enter' || e.key === ' ') {
              e.preventDefault();
              openUpload([]);
            }
          }}
        >
          <div className="album-empty__art" aria-hidden="true">
            <span className="album-empty__card album-empty__card--a" />
            <span className="album-empty__card album-empty__card--b" />
            <span className="album-empty__icon">
              <ImagePlus size={28} strokeWidth={1.7} />
            </span>
          </div>
          <h2>这个相册还是空的</h2>
          <p>把照片直接拖到页面里，或点击这里选择照片。上传时会实时显示进度，完成后立刻出现在相册中。</p>
          <span className="btn btn--secondary">
            <FolderPlus size={16} />
            选择照片
          </span>
        </div>
      ) : (
        <PhotoGrid photos={photos} onOpen={(index) => setLightbox({ photos, index })} />
      )}

      {dragOver && (
        <Portal>
        <div className="drop-overlay" aria-hidden="true">
          <div className="drop-overlay__box">
            <Upload size={26} strokeWidth={1.8} />
            <strong>松开即可上传到「{album.name}」</strong>
            <span>支持 JPG / PNG / WebP / GIF / BMP / TIFF</span>
          </div>
        </div>
        </Portal>
      )}

      {renameOpen && (
        <RenameAlbumModal
          album={album}
          onClose={() => setRenameOpen(false)}
          onRenamed={(updated) => {
            setRenameOpen(false);
            setDetail((prev) => (prev ? { ...prev, album: updated } : prev));
            if (updated.id !== id) navigate(`/albums/${updated.id}`, { replace: true });
            void refresh();
          }}
        />
      )}

      {deleteOpen && (
        <DeleteAlbumModal
          album={album}
          onClose={() => setDeleteOpen(false)}
          onDeleted={() => {
            setDeleteOpen(false);
            void refresh();
            navigate('/albums', { replace: true });
          }}
        />
      )}

      {uploadOpen && (
        <UploadModal
          mode="add"
          album={album}
          initialFiles={dropFiles}
          onClose={closeUpload}
          onChanged={() => {
            void refresh();
          }}
          onDone={() => closeUpload()}
        />
      )}

      {lightbox && (
        <Lightbox
          photos={lightbox.photos}
          index={lightbox.index}
          onIndexChange={(i) => setLightbox((prev) => (prev ? { ...prev, index: i } : prev))}
          onClose={() => setLightbox(null)}
          contextLabel={`${album.name} · ${photos.length} 张`}
        />
      )}
    </div>
  );
}
