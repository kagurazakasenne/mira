import { useEffect, useId, useRef, useState, type KeyboardEvent as ReactKeyboardEvent } from 'react';
import { MoreHorizontal, Pencil, Trash2 } from 'lucide-react';
import type { AlbumView } from '../types';

interface AlbumMenuProps {
  album: Pick<AlbumView, 'name'>;
  onRename: () => void;
  onDelete: () => void;
  /** extra class for the positioning wrapper, e.g. album-card__menu floats over a cover */
  className?: string;
  /** extra class for the round trigger button */
  triggerClassName?: string;
  /** side the dropdown grows from */
  align?: 'left' | 'right';
}

/**
 * One overflow trigger for every album-level action. Rename and delete live
 * together in a small glass menu so an album card never grows a row of
 * buttons and the same gesture works on the card and on the album page.
 */
export function AlbumMenu({ album, onRename, onDelete, className = '', triggerClassName = '', align = 'left' }: AlbumMenuProps) {
  const [open, setOpen] = useState(false);
  const wrapRef = useRef<HTMLDivElement>(null);
  const btnRef = useRef<HTMLButtonElement>(null);
  const firstItemRef = useRef<HTMLButtonElement>(null);
  const menuId = useId();

  // Move focus into the menu once it is open so arrow keys / Tab work at once.
  useEffect(() => {
    if (open) firstItemRef.current?.focus({ preventScroll: true });
  }, [open]);

  useEffect(() => {
    if (!open) return;
    const close = (restoreFocus: boolean) => {
      setOpen(false);
      if (restoreFocus) btnRef.current?.focus({ preventScroll: true });
    };
    const onPointerDown = (e: PointerEvent) => {
      if (wrapRef.current && !wrapRef.current.contains(e.target as Node)) close(false);
    };
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault();
        e.stopPropagation();
        close(true);
      }
    };
    const onFocusIn = (e: FocusEvent) => {
      if (wrapRef.current && !wrapRef.current.contains(e.target as Node)) close(false);
    };
    document.addEventListener('pointerdown', onPointerDown, true);
    document.addEventListener('keydown', onKeyDown, true);
    document.addEventListener('focusin', onFocusIn);
    return () => {
      document.removeEventListener('pointerdown', onPointerDown, true);
      document.removeEventListener('keydown', onKeyDown, true);
      document.removeEventListener('focusin', onFocusIn);
    };
  }, [open]);

  const onTriggerKeyDown = (e: ReactKeyboardEvent<HTMLButtonElement>) => {
    if (e.key === 'ArrowDown' && !open) {
      e.preventDefault();
      setOpen(true);
    }
  };

  const onMenuKeyDown = (e: ReactKeyboardEvent<HTMLDivElement>) => {
    if (e.key !== 'ArrowDown' && e.key !== 'ArrowUp' && e.key !== 'Home' && e.key !== 'End') return;
    e.preventDefault();
    const items = Array.from(e.currentTarget.querySelectorAll<HTMLButtonElement>('[role="menuitem"]'));
    if (items.length === 0) return;
    const at = items.indexOf(document.activeElement as HTMLButtonElement);
    let next = 0;
    if (e.key === 'ArrowDown') next = at < 0 ? 0 : (at + 1) % items.length;
    else if (e.key === 'ArrowUp') next = at <= 0 ? items.length - 1 : at - 1;
    else if (e.key === 'End') next = items.length - 1;
    items[next].focus({ preventScroll: true });
  };

  const pick = (action: () => void) => {
    setOpen(false);
    action();
  };

  return (
    <div className={`album-menu${open ? ' is-open' : ''}${className ? ` ${className}` : ''}`} ref={wrapRef}>
      <button
        ref={btnRef}
        type="button"
        className={`album-menu__trigger${triggerClassName ? ` ${triggerClassName}` : ''}`}
        aria-haspopup="menu"
        aria-expanded={open}
        aria-controls={open ? menuId : undefined}
        aria-label={`管理相册「${album.name}」`}
        title="重命名、删除"
        onClick={() => setOpen((v) => !v)}
        onKeyDown={onTriggerKeyDown}
      >
        <MoreHorizontal size={16} strokeWidth={2.2} />
      </button>
      {open && (
        <div
          className={`album-menu__panel album-menu__panel--${align}`}
          id={menuId}
          role="menu"
          aria-label={`相册「${album.name}」的操作`}
          onKeyDown={onMenuKeyDown}
        >
          <button ref={firstItemRef} type="button" role="menuitem" className="album-menu__item" onClick={() => pick(onRename)}>
            <Pencil size={15} strokeWidth={1.9} />
            <span>重命名</span>
          </button>
          <div className="album-menu__sep" role="separator" />
          <button
            type="button"
            role="menuitem"
            className="album-menu__item album-menu__item--danger"
            onClick={() => pick(onDelete)}
          >
            <Trash2 size={15} strokeWidth={1.9} />
            <span>删除相册</span>
          </button>
        </div>
      )}
    </div>
  );
}
