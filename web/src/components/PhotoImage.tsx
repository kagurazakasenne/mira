import { memo, useEffect, useRef, useState } from 'react';
import { ImageOff } from 'lucide-react';
import { photoPreview, photoThumb } from '../api';

interface PhotoImageProps {
  id: string;
  alt: string;
  color?: string;
  variant?: 'thumb' | 'preview';
  className?: string;
  eager?: boolean;
  imgClassName?: string;
}

/**
 * Lazy image with an average-color placeholder and a soft fade-in. It never
 * requests the original file: grids use the 640px thumb and the wall uses the
 * 1600px preview, both served from the SSD cache.
 */
export const PhotoImage = memo(function PhotoImage({ id, alt, color, variant = 'thumb', className = '', eager = false, imgClassName = '' }: PhotoImageProps) {
  const [loaded, setLoaded] = useState(false);
  const [failed, setFailed] = useState(false);
  const ref = useRef<HTMLImageElement | null>(null);
  const src = variant === 'preview' ? photoPreview(id) : photoThumb(id);

  useEffect(() => {
    setLoaded(false);
    setFailed(false);
    if (ref.current?.complete && ref.current.naturalWidth > 0) {
      setLoaded(true);
    }
  }, [src]);

  return (
    <span
      className={`photo-img ${loaded ? 'is-loaded' : ''} ${failed ? 'is-failed' : ''} ${className}`}
      style={{ backgroundColor: color || 'var(--skeleton)' }}
    >
      {failed ? (
        <span className="photo-img__fallback" aria-label="图片无法显示">
          <ImageOff size={20} strokeWidth={1.7} />
        </span>
      ) : (
        <img
          ref={ref}
          className={imgClassName}
          src={src}
          alt={alt}
          loading={eager ? 'eager' : 'lazy'}
          decoding="async"
          draggable={false}
          onLoad={() => setLoaded(true)}
          onError={() => setFailed(true)}
        />
      )}
    </span>
  );
});
