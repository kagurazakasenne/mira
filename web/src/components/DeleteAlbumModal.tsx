import { useEffect, useRef, useState } from 'react';
import { AlertCircle, Loader2, ShieldCheck, Trash2, X } from 'lucide-react';
import { api } from '../api';
import { errorMessage } from '../context/AppDataContext';
import { useToast } from '../context/ToastContext';
import { Portal } from './Portal';
import type { AlbumDeleteResult, AlbumView } from '../types';

interface DeleteAlbumModalProps {
  album: Pick<AlbumView, 'id' | 'name' | 'count'>;
  onClose: () => void;
  onDeleted: (result: AlbumDeleteResult) => void;
}

/**
 * Confirmation for deleting an album. Deletion is deliberately reversible:
 * the folder is parked in the library's hidden .mira-trash directory instead of
 * being erased, so the copy says exactly where the photos go and how to get
 * them back. The safe action (取消) owns the initial focus.
 */
export function DeleteAlbumModal({ album, onClose, onDeleted }: DeleteAlbumModalProps) {
  const toast = useToast();
  const [deleting, setDeleting] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const cancelRef = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    cancelRef.current?.focus({ preventScroll: true });
  }, []);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && !deleting) onClose();
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [onClose, deleting]);

  const confirm = async () => {
    if (deleting) return;
    setDeleting(true);
    setError(null);
    try {
      const result = await api.deleteAlbum(album.id);
      toast(
        result.photos > 0
          ? `已删除相册「${result.name}」，${result.photos} 张照片已移入 .mira-trash`
          : `已删除相册「${result.name}」`,
        'success',
      );
      onDeleted(result);
    } catch (err) {
      setError(errorMessage(err, '删除失败，请稍后再试'));
      setDeleting(false);
    }
  };

  return (
    <Portal>
      <div
        className="modal-backdrop"
        onMouseDown={(e) => {
          if (e.target === e.currentTarget && !deleting) onClose();
        }}
      >
        <div
          className="modal confirm-modal delete-modal"
          role="alertdialog"
          aria-modal="true"
          aria-labelledby="delete-title"
          aria-describedby="delete-desc"
        >
          <div className="modal__head">
            <div className="delete-modal__head">
              <span className="delete-modal__icon" aria-hidden="true">
                <Trash2 size={18} strokeWidth={1.9} />
              </span>
              <div>
                <h2 className="modal__title" id="delete-title">
                  删除相册「{album.name}」？
                </h2>
                <p className="modal__subtitle" id="delete-desc">
                  {album.count > 0 ? (
                    <>
                      相册里的 <strong>{album.count} 张照片</strong>会从照片墙、相册、时间线和地点中移除，对应的预览缓存也会一并清理。
                    </>
                  ) : (
                    <>这个相册还是空的，删除后它不再出现在相册列表里。</>
                  )}
                </p>
              </div>
            </div>
            <button type="button" className="icon-btn" onClick={onClose} disabled={deleting} aria-label="关闭">
              <X size={19} />
            </button>
          </div>

          <div className="delete-modal__note">
            <ShieldCheck size={16} strokeWidth={1.9} aria-hidden="true" />
            <span>
              照片文件夹不会被立刻抹掉：它会被移到照片库根目录下的隐藏文件夹 <code>.mira-trash</code> 里（整理照片库时会自动跳过）。需要找回时，把它移回照片库根目录，再整理一次即可。
            </span>
          </div>

          {error && (
            <div className="form-error" role="alert">
              <AlertCircle size={16} />
              <span>{error}</span>
            </div>
          )}

          <div className="modal__actions">
            <button ref={cancelRef} type="button" className="btn btn--ghost" onClick={onClose} disabled={deleting}>
              取消
            </button>
            <button type="button" className="btn btn--danger" onClick={() => void confirm()} disabled={deleting}>
              {deleting ? <Loader2 size={16} className="spin" /> : <Trash2 size={16} />}
              {deleting ? '正在删除…' : '删除相册'}
            </button>
          </div>
        </div>
      </div>
    </Portal>
  );
}
