import { useCallback, useEffect, useMemo, useState } from 'react';
import { Link } from 'react-router-dom';
import { AlertCircle, MapPin, RefreshCw } from 'lucide-react';
import { api } from '../api';
import { PhotoImage } from '../components/PhotoImage';
import { errorMessage, useAppData } from '../context/AppDataContext';
import type { LocationView } from '../types';

export function LocationsPage() {
  const { generation } = useAppData();
  const [locations, setLocations] = useState<LocationView[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback(async () => {
    try {
      const data = await api.locations();
      setLocations(data);
      setError(null);
    } catch (err) {
      setError(errorMessage(err, '无法加载地点'));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load, generation]);

  const totalPhotos = useMemo(() => locations.reduce((sum, l) => sum + l.count, 0), [locations]);

  return (
    <div className="page">
      <div className="page-head">
        <div>
          <div className="page-eyebrow">地点</div>
          <h1 className="page-title">照片记得，你去过哪里。</h1>
          <p className="page-desc">
            {locations.length > 0
              ? `${locations.length} 个地点 · 共 ${totalPhotos} 张照片 · 根据照片里的 GPS 信息离线归组`
              : '带 GPS 信息的照片，会自动按附近的城市与地区归组'}
          </p>
        </div>
      </div>

      {loading ? (
        <div className="place-grid" aria-label="正在加载地点">
          {Array.from({ length: 6 }).map((_, i) => (
            <div key={i} className="skeleton place-card-skeleton" />
          ))}
        </div>
      ) : error ? (
        <div className="state-card">
          <div className="state-card__icon state-card__icon--error">
            <AlertCircle size={24} />
          </div>
          <h2>地点没有加载出来</h2>
          <p>{error}</p>
          <button type="button" className="btn btn--secondary" onClick={() => void load()}>
            <RefreshCw size={15} />
            重试
          </button>
        </div>
      ) : locations.length === 0 ? (
        <div className="state-card">
          <div className="state-card__icon">
            <MapPin size={26} strokeWidth={1.7} />
          </div>
          <h2>还没有可以按地点浏览的照片</h2>
          <p>整理一次照片库后，带 GPS 信息的照片会出现在这里；没有 GPS 的照片会安静地待在相册与时间线里。</p>
          <div className="state-card__actions">
            <Link to="/" className="btn btn--primary">
              去照片墙整理
            </Link>
            <Link to="/albums" className="btn btn--secondary">
              浏览相册
            </Link>
          </div>
        </div>
      ) : (
        <div className="place-grid">
          {locations.map((loc) => (
            <Link key={loc.key} to={`/locations/${encodeURIComponent(loc.key)}`} className="place-card">
              <div className="place-card__media" style={{ backgroundColor: loc.cover?.color || 'var(--surface-2)' }}>
                {loc.cover && (
                  <PhotoImage id={loc.cover.id} alt={loc.name} color={loc.cover.color} variant="thumb" />
                )}
                <div className="place-card__scrim" aria-hidden="true" />
                <span className="place-card__badge">{loc.count} 张</span>
                <div className="place-card__text">
                  <span className="place-card__region">
                    <MapPin size={13} strokeWidth={2} />
                    {loc.region}
                  </span>
                  <span className="place-card__name">{loc.name}</span>
                </div>
              </div>
            </Link>
          ))}
        </div>
      )}
    </div>
  );
}
