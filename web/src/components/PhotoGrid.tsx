import type { PhotoCard } from '../types';
import { formatDateShort } from '../lib/format';
import { PhotoImage } from './PhotoImage';

interface PhotoGridProps {
  photos: PhotoCard[];
  onOpen: (index: number) => void;
}

export function PhotoGrid({ photos, onOpen }: PhotoGridProps) {
  return (
    <div className="photo-grid">
      {photos.map((p, i) => (
        <button
          key={p.id}
          type="button"
          className="photo-cell"
          style={{ backgroundColor: p.color || 'var(--skeleton)' }}
          onClick={() => onOpen(i)}
          aria-label={`查看照片 ${p.title}`}
        >
          <PhotoImage id={p.id} alt={p.title} color={p.color} variant="thumb" />
          <span className="photo-cell__meta" aria-hidden="true">
            <span className="photo-cell__date">{formatDateShort(p.taken_at)}</span>
            {p.location_name && <span className="photo-cell__place">{p.location_name}</span>}
          </span>
        </button>
      ))}
    </div>
  );
}
