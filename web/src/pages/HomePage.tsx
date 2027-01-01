import { useCallback, useEffect, useRef, useState } from 'react';
import { Link } from 'react-router-dom';
import {
  AlertCircle,
  FolderPlus,
  HardDrive,
  Loader2,
  Maximize2,
  Minimize2,
  Pause,
  Play,
  Shuffle,
  Sparkles,
} from 'lucide-react';
import { Lightbox } from '../components/Lightbox';
import { LogoMark } from '../components/Logo';
import { Portal } from '../components/Portal';
import { PhotoImage } from '../components/PhotoImage';
import { useAppData } from '../context/AppDataContext';
import { usePageVisible } from '../hooks/usePageVisible';
import { useWallLive } from '../hooks/useWallLive';
import { formatClock, formatClockDate, formatWallInterval } from '../lib/format';
import type { PhotoCard, ScanJob } from '../types';

interface LightboxState {
  photos: PhotoCard[];
  index: number;
}

function ScanProgress({ job }: { job: ScanJob }) {
  const pct = job.total > 0 ? Math.round((job.processed / job.total) * 100) : 0;
  const label =
    job.phase === 'walking'
      ? '正在查看文件夹…'
      : job.phase === 'saving'
        ? '正在保存索引…'
        : `正在整理 ${job.processed}/${job.total}`;
  return (
    <div className="scan-inline">
      <div className="scan-inline__head">
        <span>{label}</span>
        <span>{job.total > 0 ? `${pct}%` : ''}</span>
      </div>
      <div className={`progress${job.total === 0 ? ' progress--indeterminate' : ''}`}>
        <span className="progress__bar" style={{ width: job.total > 0 ? `${pct}%` : '35%' }} />
      </div>
      {job.current && <div className="scan-inline__current">{job.current}</div>}
    </div>
  );
}

// The clock lives in its own component so the once-per-second tick re-renders
// only the time text, never the wall tiles or their images.
function WallClock() {
  const visible = usePageVisible();
  const [now, setNow] = useState(() => new Date());
  useEffect(() => {
    if (!visible) return undefined;
    setNow(new Date());
    const timer = window.setInterval(() => setNow(new Date()), 1000);
    return () => window.clearInterval(timer);
  }, [visible]);
  return (
    <div className="wall__clock">
      <span className="wall__time">{formatClock(now)}</span>
      <span className="wall__date">{formatClockDate(now)}</span>
    </div>
  );
}

export function HomePage() {
  const { overview, scan, scanning, startScan, generation } = useAppData();
  const [paused, setPaused] = useState(false);
  const [immersive, setImmersive] = useState(false);
  const [lightbox, setLightbox] = useState<LightboxState | null>(null);
  const visible = usePageVisible();

  const hasPhotos = Boolean(overview && overview.photo_count > 0);
  const wallEnabled = hasPhotos && !paused && visible && !lightbox;
  const wall = useWallLive(wallEnabled, 8, `${overview?.photo_count ?? 0}:${generation}`);
  const lightboxRef = useRef<LightboxState | null>(null);
  lightboxRef.current = lightbox;

  const exitImmersive = useCallback(() => {
    setImmersive(false);
    if (document.fullscreenElement) {
      void document.exitFullscreen().catch(() => undefined);
    }
  }, []);

  const enterImmersive = () => {
    setImmersive(true);
    const el = document.documentElement;
    if (el.requestFullscreen && !document.fullscreenElement) {
      void el.requestFullscreen().catch(() => undefined);
    }
  };

  useEffect(() => {
    const onFs = () => {
      if (!document.fullscreenElement) setImmersive(false);
    };
    document.addEventListener('fullscreenchange', onFs);
    return () => document.removeEventListener('fullscreenchange', onFs);
  }, []);

  useEffect(() => {
    if (!immersive) return undefined;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && !lightboxRef.current) exitImmersive();
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [immersive, exitImmersive]);

  useEffect(() => {
    if (!immersive) return undefined;
    document.body.classList.add('no-scroll');
    return () => document.body.classList.remove('no-scroll');
  }, [immersive]);

  if (!overview) return null;

  const libraries = overview.libraries || [];
  const hasLibraries = libraries.length > 0;
  const lastScan = scan || overview.scan || null;
  const noPhotosAfterScan = !hasPhotos && lastScan && !lastScan.running && lastScan.phase === 'done';

  if (!hasPhotos) {
    return (
      <div className="page wall-empty">
        <div className="wall-empty__glow wall-empty__glow--a" aria-hidden="true" />
        <div className="wall-empty__glow wall-empty__glow--b" aria-hidden="true" />
        <div className="wall-empty__inner">
          <div className="wall-empty__mark">
            <LogoMark size={58} />
          </div>
          <h1 className="wall-empty__title">把第一束光，放进相册。</h1>
          <p className="wall-empty__desc">
            整理一次照片库，这里就会拼出一面只属于你的随机照片墙。之后每一次轮换，都只读固态盘里的预览缩略图。
          </p>

          {scanning && scan && <ScanProgress job={scan} />}

          {noPhotosAfterScan && (
            <div className="scan-note">
              <AlertCircle size={17} />
              <div>
                <strong>还没有找到可以展示的照片</strong>
                <p>
                  {lastScan.errors && lastScan.errors.length > 0
                    ? lastScan.errors[0]
                    : '把 JPG / PNG / WebP 等照片放进照片库的文件夹后，再整理一次即可。'}
                </p>
              </div>
            </div>
          )}

          <div className="wall-empty__actions">
            {hasLibraries ? (
              <button
                type="button"
                className="btn btn--primary btn--lg"
                onClick={() => void startScan()}
                disabled={scanning}
              >
                {scanning ? <Loader2 size={17} className="spin" /> : <Sparkles size={17} />}
                {scanning ? '正在整理照片库…' : noPhotosAfterScan ? '重新整理照片库' : '开始整理照片库'}
              </button>
            ) : (
              <Link to="/settings" className="btn btn--primary btn--lg">
                <HardDrive size={17} />
                添加照片库位置
              </Link>
            )}
            <Link to="/albums?new=1" className="btn btn--secondary btn--lg">
              <FolderPlus size={17} />
              新建相册
            </Link>
          </div>

          <div className="wall-empty__note">
            <HardDrive size={14} />
            <span>只有你点击整理或上传时才会访问机械盘，平时它继续安静休眠</span>
          </div>
        </div>
      </div>
    );
  }

  const items = wall.items.slice(0, 8);
  const count = items.length;
  const loading = count === 0;
  const gridClass = `wall__grid wall__grid--n${loading ? 8 : count}`;
  const playing = !paused;
  const noteNode = paused ? (
    '已暂停轮换'
  ) : loading || wall.status === 'connecting' ? (
    '正在连接实时轮换…'
  ) : (
    <>
      每 <span className="wall__note-em">{formatWallInterval(wall.interval)}</span>随机轮换
    </>
  );
  const noteExtra = paused ? '当前画面保持静止' : !loading && wall.status === 'live' ? '仅在你观看时运行' : '';

  // The photo mosaic fills the whole wall edge to edge. Clock/brand sit on the
  // top scrim; status text and controls float over the bottom of the mosaic on
  // a soft gradient so no black band steals height from the photos (most
  // noticeable in fullscreen frame mode). The text sits in a glass chip that
  // stays crisp on bright or busy images.
  const wallSection = (
    <section className={`wall${immersive ? ' wall--immersive' : ''}`} aria-label="照片墙">
      <div className="wall__stage">
        <div className={gridClass}>
          {loading
            ? Array.from({ length: 8 }).map((_, i) => (
                <div key={i} className={`wall__tile wall__tile--${i + 1} wall__tile--skeleton`} aria-hidden="true" />
              ))
            : items.map((p, i) => (
                <button
                  key={p.id}
                  type="button"
                  className={`wall__tile wall__tile--${i + 1}`}
                  style={{ backgroundColor: p.color || '#14171b', animationDelay: `${i * 34}ms` }}
                  onClick={() => setLightbox({ photos: items, index: i })}
                  aria-label={`查看照片 ${p.title}`}
                >
                  <PhotoImage id={p.id} alt={p.title} color={p.color} variant="preview" eager />
                  <span className="wall__tile-caption" aria-hidden="true">
                    {p.location_name || p.album_name || 'Mira'}
                  </span>
                </button>
              ))}
        </div>

        <div className="wall__scrim wall__scrim--top" aria-hidden="true" />

        <div className="wall__top">
          <WallClock />
          <div className="wall__brand">
            <LogoMark size={30} />
            <div className="wall__brand-text">
              <span className="wall__brand-name">Mira</span>
              <span className="wall__brand-sub">弥光相册 · 照片墙</span>
            </div>
          </div>
        </div>
      </div>

      <div className="wall__bar">
        <div className="wall__note">
          <span className={`wall__live-dot${playing && wall.status === 'live' ? ' is-live' : ''}`} aria-hidden="true" />
          <span className="wall__note-text">
            {noteNode}
            {noteExtra && (
              <>
                <span className="wall__note-sep" aria-hidden="true" />
                <span className="wall__note-extra">{noteExtra}</span>
              </>
            )}
          </span>
        </div>
        <div className="wall__controls">
          <button
            type="button"
            className="wall-btn"
            onClick={() => setPaused((v) => !v)}
            aria-label={paused ? '继续轮换' : '暂停轮换'}
            title={paused ? '继续轮换' : '暂停轮换'}
          >
            {paused ? <Play size={15} fill="currentColor" /> : <Pause size={15} fill="currentColor" />}
            <span>{paused ? '继续' : '暂停'}</span>
          </button>
          <button
            type="button"
            className="wall-btn"
            onClick={() => {
              if (paused) setPaused(false);
              wall.requestNext();
            }}
            aria-label="换一批照片"
            title="换一批照片"
          >
            <Shuffle size={15} />
            <span>换一批</span>
          </button>
          <button
            type="button"
            className="wall-btn"
            onClick={() => (immersive ? exitImmersive() : enterImmersive())}
            aria-label={immersive ? '退出相框模式（Esc）' : '进入相框模式'}
            title={immersive ? '退出相框模式 (Esc)' : '相框模式'}
          >
            {immersive ? <Minimize2 size={15} /> : <Maximize2 size={15} />}
            <span>{immersive ? '退出相框' : '相框模式'}</span>
            {immersive && (
              <kbd className="wall-btn__kbd" aria-hidden="true">
                Esc
              </kbd>
            )}
          </button>
        </div>
      </div>
    </section>
  );

  return (
    <div className="page page--wall">
      {immersive ? <Portal>{wallSection}</Portal> : wallSection}

      {lightbox && (
        <Lightbox
          photos={lightbox.photos}
          index={lightbox.index}
          onIndexChange={(i) => setLightbox((prev) => (prev ? { ...prev, index: i } : prev))}
          onClose={() => setLightbox(null)}
          contextLabel="照片墙 · 随机轮换"
        />
      )}
    </div>
  );
}
