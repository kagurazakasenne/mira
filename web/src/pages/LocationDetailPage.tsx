import { useCallback, useEffect, useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import { AlertCircle, ChevronLeft, MapPin, RefreshCw } from 'lucide-react';
import { api } from '../api';
import { Lightbox } from '../components/Lightbox';
import { PhotoGrid } from '../components/PhotoGrid';
import { PhotoImage } from '../components/PhotoImage';
import { errorMessage, useAppData } from '../context/AppDataContext';
import { formatCoords } from '../lib/format';
import type { LocationDetail, PhotoCard } from '../types';

interface LightboxState {
  photos: PhotoCard[];
  index: number;
}

export function LocationDetailPage() {
  const { key = '' } = useParams();
  const { generation } = useAppData();
  const [detail, setDetail] = useState<LocationDetail | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [lightbox, setLightbox] = useState<LightboxState | null>(null);

  const load = useCallback(async () => {
    try {
      const data = await api.location(key);
      setDetail(data);
      setError(null);
    } catch (err) {
      setError(errorMessage(err, '无法加载这个地点'));
    } finally {
      setLoading(false);
    }
  }, [key]);

  useEffect(() => {
    setLoading(true);
    setDetail(null);
    setError(null);
    void load();
  }, [load, generation]);

  useEffect(() => {
    window.scrollTo({ top: 0 });
  }, [key]);

  if (loading) {
    return (
      <div className="page">
        <div className="skeleton skeleton--line skeleton--short" style={{ width: 110, marginBottom: 20 }} />
        <div className="skeleton place-hero-skeleton" />
        <div className="photo-grid" style={{ marginTop: 22 }}>
          {Array.from({ length: 10 }).map((_, i) => (
            <div key={i} className="skeleton photo-cell-skeleton" />
          ))}
        </div>
      </div>
    );
  }

  if (error || !detail) {
    return (
      <div className="page">
        <Link to="/locations" className="back-link">
          <ChevronLeft size={16} />
          全部地点
        </Link>
        <div className="state-card" style={{ marginTop: 24 }}>
          <div className="state-card__icon state-card__icon--error">
            <AlertCircle size={24} />
          </div>
          <h2>这个地点暂时打不开</h2>
          <p>{error || '可能照片已经被移走，或者照片库还没有重新整理。'}</p>
          <div className="state-card__actions">
            <button type="button" className="btn btn--secondary" onClick={() => void load()}>
              <RefreshCw size={15} />
              重试
            </button>
            <Link to="/locations" className="btn btn--primary">
              返回地点
            </Link>
          </div>
        </div>
      </div>
    );
  }

  const hasCoords = detail.lat !== 0 || detail.lon !== 0;
  const coords = hasCoords ? formatCoords(detail.lat, detail.lon) : '';

  return (
    <div className="page">
      <Link to="/locations" className="back-link">
        <ChevronLeft size={16} />
        全部地点
      </Link>

      <div className="place-hero" style={{ backgroundColor: detail.cover?.color || '#0e3a40' }}>
        {detail.cover && (
          <PhotoImage id={detail.cover.id} alt={detail.name} color={detail.cover.color} variant="preview" eager className="place-hero__bg" />
        )}
        <div className="place-hero__scrim" aria-hidden="true" />
        <div className="place-hero__content">
          <div className="place-hero__region">
            <MapPin size={14} strokeWidth={2} />
            {detail.region}
          </div>
          <h1 className="place-hero__name">{detail.name}</h1>
          <div className="place-hero__meta">
            {detail.count} 张照片{coords ? ` · ${coords}` : ''}
          </div>
        </div>
      </div>

      <div className="place-photos">
        <PhotoGrid photos={detail.photos} onOpen={(index) => setLightbox({ photos: detail.photos, index })} />
      </div>

      {lightbox && (
        <Lightbox
          photos={lightbox.photos}
          index={lightbox.index}
          onIndexChange={(i) => setLightbox((prev) => (prev ? { ...prev, index: i } : prev))}
          onClose={() => setLightbox(null)}
          contextLabel={`${detail.name} · ${detail.count} 张`}
        />
      )}
    </div>
  );
}
