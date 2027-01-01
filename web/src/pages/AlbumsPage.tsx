import { useCallback, useEffect, useMemo, useState } from 'react';
import { Link, useNavigate, useSearchParams } from 'react-router-dom';
import { AlertCircle, FolderPlus, Loader2, Plus, RefreshCw } from 'lucide-react';
import { api } from '../api';
import { AlbumMenu } from '../components/AlbumMenu';
import { DeleteAlbumModal } from '../components/DeleteAlbumModal';
import { PhotoImage } from '../components/PhotoImage';
import { RenameAlbumModal } from '../components/RenameAlbumModal';
import { UploadModal } from '../components/UploadModal';
import { errorMessage, useAppData } from '../context/AppDataContext';
import { formatYearRange } from '../lib/format';
import type { AlbumView } from '../types';

function AlbumCover({ album }: { album: AlbumView }) {
  const covers = (album.covers || []).slice(0, 4);
  if (covers.length === 0) {
    return (
      <div className="album-card__empty">
        <span className="album-card__empty-icon">
          <FolderPlus size={26} strokeWidth={1.7} />
        </span>
        <span>空相册 · 等待第一张照片</span>
      </div>
    );
  }
  if (covers.length === 1) {
    return <PhotoImage id={covers[0].id} alt={album.name} color={covers[0].color} className="album-card__single" />;
  }
  return (
    <div className={`album-collage album-collage--${covers.length}`}>
      {covers.map((c) => (
        <PhotoImage key={c.id} id={c.id} alt={album.name} color={c.color} className="album-collage__cell" />
      ))}
    </div>
  );
}

export function AlbumsPage() {
  const navigate = useNavigate();
  const [searchParams, setSearchParams] = useSearchParams();
  const { overview, generation, refresh } = useAppData();
  const [albums, setAlbums] = useState<AlbumView[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [modalOpen, setModalOpen] = useState(() => searchParams.get('new') === '1');
  const [renameTarget, setRenameTarget] = useState<AlbumView | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<AlbumView | null>(null);
  const [libFilter, setLibFilter] = useState<string>('all');

  const load = useCallback(async () => {
    try {
      const data = await api.albums();
      setAlbums(data);
      setError(null);
    } catch (err) {
      setError(errorMessage(err, '无法加载相册'));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load, generation]);

  useEffect(() => {
    if (searchParams.get('new') === '1') setModalOpen(true);
  }, [searchParams]);

  const libraries = overview?.libraries || [];
  const visibleAlbums = useMemo(
    () => (libFilter === 'all' ? albums : albums.filter((a) => a.library_id === libFilter)),
    [albums, libFilter],
  );
  const totalPhotos = useMemo(() => albums.reduce((sum, a) => sum + a.count, 0), [albums]);

  const closeModal = () => {
    setModalOpen(false);
    if (searchParams.has('new')) setSearchParams({}, { replace: true });
    void refresh();
    void load();
  };

  return (
    <div className="page">
      <div className="page-head">
        <div>
          <div className="page-eyebrow">相册</div>
          <h1 className="page-title">一册一册，收好每一段光。</h1>
          <p className="page-desc">
            {albums.length} 个相册 · 共 {totalPhotos} 张照片 · 一个文件夹就是一个相册
          </p>
        </div>
        <div className="page-head__actions">
          <button type="button" className="btn btn--primary" onClick={() => setModalOpen(true)}>
            <Plus size={17} strokeWidth={2.2} />
            新建相册
          </button>
        </div>
      </div>

      {libraries.length > 1 && albums.length > 0 && (
        <div className="chip-row" role="tablist" aria-label="按照片库筛选">
          <button
            type="button"
            className={`chip${libFilter === 'all' ? ' is-active' : ''}`}
            onClick={() => setLibFilter('all')}
            aria-pressed={libFilter === 'all'}
          >
            全部
            <span>{albums.length}</span>
          </button>
          {libraries.map((lib) => {
            const n = albums.filter((a) => a.library_id === lib.id).length;
            return (
              <button
                key={lib.id}
                type="button"
                className={`chip${libFilter === lib.id ? ' is-active' : ''}`}
                onClick={() => setLibFilter(lib.id)}
                aria-pressed={libFilter === lib.id}
              >
                {lib.name}
                <span>{n}</span>
              </button>
            );
          })}
        </div>
      )}

      {loading ? (
        <div className="album-grid" aria-label="正在加载相册">
          {Array.from({ length: 6 }).map((_, i) => (
            <div key={i} className="album-card album-card--skeleton">
              <div className="skeleton album-card__cover-skeleton" />
              <div className="skeleton skeleton--line" style={{ width: '55%' }} />
              <div className="skeleton skeleton--line skeleton--short" style={{ width: '35%' }} />
            </div>
          ))}
        </div>
      ) : error ? (
        <div className="state-card">
          <div className="state-card__icon state-card__icon--error">
            <AlertCircle size={24} />
          </div>
          <h2>相册没有加载出来</h2>
          <p>{error}</p>
          <button type="button" className="btn btn--secondary" onClick={() => void load()}>
            <RefreshCw size={15} />
            重试
          </button>
        </div>
      ) : visibleAlbums.length === 0 ? (
        <div className="state-card">
          <div className="state-card__icon">
            <FolderPlus size={26} strokeWidth={1.7} />
          </div>
          <h2>{albums.length === 0 ? '还没有相册' : '这个照片库里还没有相册'}</h2>
          <p>
            {albums.length === 0
              ? '在照片库根目录下新建文件夹，或直接在这里新建相册并拖入照片。整理一次之后，每个文件夹都会变成一个相册。'
              : '换一个照片库看看，或者新建一个相册并拖入照片。'}
          </p>
          <div className="state-card__actions">
            <button type="button" className="btn btn--primary" onClick={() => setModalOpen(true)}>
              <Plus size={16} />
              新建相册
            </button>
            <Link to="/" className="btn btn--secondary">
              去照片墙整理
            </Link>
          </div>
        </div>
      ) : (
        <div className="album-grid">
          {visibleAlbums.map((album) => {
            const meta: string[] = [];
            if (libraries.length > 1 && album.library_name) meta.push(album.library_name);
            if (album.count > 0) {
              meta.push(`${album.count} 张`);
              const range = formatYearRange(album.year_min, album.year_max);
              if (range) meta.push(range);
            } else {
              meta.push('空相册');
            }
            return (
              <div key={album.id} className="album-card">
                <Link to={`/albums/${album.id}`} className="album-card__link">
                  <div className="album-card__cover" style={{ backgroundColor: album.cover?.color || 'var(--surface-2)' }}>
                    <AlbumCover album={album} />
                    {album.count > 0 && <span className="album-card__badge">{album.count} 张</span>}
                  </div>
                  <div className="album-card__body">
                    <div className="album-card__name">{album.name}</div>
                    <div className="album-card__meta">{meta.join(' · ')}</div>
                  </div>
                </Link>
                {album.renamable !== false && (
                  <AlbumMenu
                    album={album}
                    className="album-card__menu"
                    onRename={() => setRenameTarget(album)}
                    onDelete={() => setDeleteTarget(album)}
                  />
                )}
              </div>
            );
          })}
        </div>
      )}

      {renameTarget && (
        <RenameAlbumModal
          album={renameTarget}
          onClose={() => setRenameTarget(null)}
          onRenamed={() => {
            setRenameTarget(null);
            void refresh();
            void load();
          }}
        />
      )}

      {deleteTarget && (
        <DeleteAlbumModal
          album={deleteTarget}
          onClose={() => setDeleteTarget(null)}
          onDeleted={() => {
            setDeleteTarget(null);
            void refresh();
            void load();
          }}
        />
      )}

      {modalOpen && (
        <UploadModal
          mode="create"
          libraries={libraries}
          defaultLibraryId={overview?.libraries.find((l) => l.is_default)?.id || libraries[0]?.id}
          onClose={closeModal}
          onChanged={() => {
            void refresh();
          }}
          onDone={(albumId) => {
            setModalOpen(false);
            if (searchParams.has('new')) setSearchParams({}, { replace: true });
            void refresh();
            navigate(`/albums/${albumId}`);
          }}
        />
      )}
    </div>
  );
}
