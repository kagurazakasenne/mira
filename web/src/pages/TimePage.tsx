import { useCallback, useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { AlertCircle, CalendarDays, RefreshCw } from 'lucide-react';
import { api } from '../api';
import { Lightbox } from '../components/Lightbox';
import { PhotoGrid } from '../components/PhotoGrid';
import { errorMessage, useAppData } from '../context/AppDataContext';
import { formatMonthCN } from '../lib/format';
import type { PhotoCard, TimelineView } from '../types';

interface LightboxState {
  photos: PhotoCard[];
  index: number;
  label: string;
}

export function TimePage() {
  const { generation } = useAppData();
  const [data, setData] = useState<TimelineView | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [lightbox, setLightbox] = useState<LightboxState | null>(null);

  const load = useCallback(async () => {
    try {
      const res = await api.timeline();
      setData(res);
      setError(null);
    } catch (err) {
      setError(errorMessage(err, '无法加载时间线'));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load, generation]);

  const jumpToYear = (year: number) => {
    const el = document.getElementById(`year-${year}`);
    if (!el) return;
    const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    el.scrollIntoView({ behavior: reduce ? 'auto' : 'smooth', block: 'start' });
  };

  return (
    <div className="page">
      <div className="page-head">
        <div>
          <div className="page-eyebrow">时间</div>
          <h1 className="page-title">沿着时间，往回走。</h1>
          <p className="page-desc">
            {data && data.total > 0
              ? `${data.total} 张照片 · 跨越 ${data.years.length} 年 · 按拍摄时间排列`
              : '照片会按照拍摄时间，自动落进对应的年份与月份'}
          </p>
        </div>
      </div>

      {loading ? (
        <div className="timeline-skeleton" aria-label="正在加载时间线">
          <div className="skeleton skeleton--line" style={{ width: 160, height: 44, marginBottom: 26 }} />
          {Array.from({ length: 2 }).map((_, i) => (
            <div key={i} style={{ marginBottom: 36 }}>
              <div className="skeleton skeleton--line" style={{ width: 140, height: 44, marginBottom: 18 }} />
              <div className="photo-grid">
                {Array.from({ length: 8 }).map((__, j) => (
                  <div key={j} className="skeleton photo-cell-skeleton" />
                ))}
              </div>
            </div>
          ))}
        </div>
      ) : error ? (
        <div className="state-card">
          <div className="state-card__icon state-card__icon--error">
            <AlertCircle size={24} />
          </div>
          <h2>时间线没有加载出来</h2>
          <p>{error}</p>
          <button type="button" className="btn btn--secondary" onClick={() => void load()}>
            <RefreshCw size={15} />
            重试
          </button>
        </div>
      ) : !data || data.years.length === 0 ? (
        <div className="state-card">
          <div className="state-card__icon">
            <CalendarDays size={26} strokeWidth={1.7} />
          </div>
          <h2>时间线上还没有照片</h2>
          <p>整理一次照片库，或者新建一个相册并上传照片，它们会按拍摄时间自动出现在这里。</p>
          <div className="state-card__actions">
            <Link to="/" className="btn btn--primary">
              去照片墙整理
            </Link>
            <Link to="/albums?new=1" className="btn btn--secondary">
              新建相册
            </Link>
          </div>
        </div>
      ) : (
        <>
          {data.years.length > 1 && (
            <div className="year-pills" role="navigation" aria-label="按年份跳转">
              {data.years.map((y) => (
                <button key={y.year} type="button" className="chip" onClick={() => jumpToYear(y.year)}>
                  {y.year}
                  <span>{y.count}</span>
                </button>
              ))}
            </div>
          )}

          <div className="timeline">
            {data.years.map((y) => (
              <section key={y.year} id={`year-${y.year}`} className="timeline-year">
                <div className="timeline-year__head">
                  <h2 className="timeline-year__num">{y.year}</h2>
                  <span className="timeline-year__count">{y.count} 张照片</span>
                </div>
                {y.months.map((m) => (
                  <div key={m.key} className="timeline-month">
                    <div className="timeline-month__label">
                      <span className="timeline-month__name">{formatMonthCN(m.month)}</span>
                      <span className="timeline-month__count">{m.count} 张</span>
                    </div>
                    <div className="timeline-month__body">
                      <PhotoGrid
                        photos={m.photos}
                        onOpen={(index) =>
                          setLightbox({
                            photos: m.photos,
                            index,
                            label: `${y.year}年${formatMonthCN(m.month)} · ${m.count} 张`,
                          })
                        }
                      />
                    </div>
                  </div>
                ))}
              </section>
            ))}
          </div>
        </>
      )}

      {lightbox && (
        <Lightbox
          photos={lightbox.photos}
          index={lightbox.index}
          onIndexChange={(i) => setLightbox((prev) => (prev ? { ...prev, index: i } : prev))}
          onClose={() => setLightbox(null)}
          contextLabel={lightbox.label}
        />
      )}
    </div>
  );
}
