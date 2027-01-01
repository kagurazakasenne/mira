import { useEffect, useRef, useState, type FormEvent } from 'react';
import { AlertCircle, Check, Loader2, X } from 'lucide-react';
import { api } from '../api';
import { errorMessage } from '../context/AppDataContext';
import { useToast } from '../context/ToastContext';
import { Portal } from './Portal';
import type { AlbumView } from '../types';

interface RenameAlbumModalProps {
  album: Pick<AlbumView, 'id' | 'name'>;
  onClose: () => void;
  onRenamed: (album: AlbumView) => void;
}

const INVALID_CHARS = /[\\/:*?"<>|]/;

/** Mirrors the server-side rules in validateAlbumName so most mistakes are caught before a round trip. */
function validateName(raw: string): string | null {
  const name = raw.trim();
  if (!name) return '请填写相册名称';
  if (name === '.' || name === '..') return '相册名称无效';
  if (name.startsWith('.')) return '相册名称不能以点号开头';
  if (name.endsWith('.')) return '相册名称不能以点号结尾';
  if ([...name].length > 60) return '相册名称不能超过 60 个字';
  if (INVALID_CHARS.test(name)) return '相册名称不能包含 / \\ : * ? " < > | 等字符';
  return null;
}

export function RenameAlbumModal({ album, onClose, onRenamed }: RenameAlbumModalProps) {
  const toast = useToast();
  const [name, setName] = useState(album.name);
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);
  const inputRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    const el = inputRef.current;
    if (!el) return;
    el.focus();
    el.select();
  }, []);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && !saving) onClose();
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [onClose, saving]);

  const trimmed = name.trim();
  const changed = trimmed !== album.name;

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    if (saving || !changed) return;
    const msg = validateName(name);
    if (msg) {
      setError(msg);
      return;
    }
    setSaving(true);
    setError(null);
    try {
      const updated = await api.renameAlbum(album.id, trimmed);
      toast(`相册已改名为「${updated.name}」`, 'success');
      onRenamed(updated);
    } catch (err) {
      setError(errorMessage(err, '改名失败，请稍后再试'));
      setSaving(false);
    }
  };

  return (
    <Portal>
      <div
        className="modal-backdrop"
        onMouseDown={(e) => {
          if (e.target === e.currentTarget && !saving) onClose();
        }}
      >
        <div className="modal confirm-modal rename-modal" role="dialog" aria-modal="true" aria-labelledby="rename-title">
          <div className="modal__head">
            <div>
              <h2 className="modal__title" id="rename-title">
                重命名相册
              </h2>
              <p className="modal__subtitle">
                相册就是照片库里的文件夹。改名会同时重命名照片库中的文件夹，<strong>照片文件不会被移动或修改</strong>，已有的预览缓存也会跟着保留。
              </p>
            </div>
            <button type="button" className="icon-btn" onClick={onClose} disabled={saving} aria-label="关闭">
              <X size={19} />
            </button>
          </div>
          <form className="rename-form" onSubmit={submit} noValidate>
            <label className="field">
              <span className="field__label">相册名称</span>
              <input
                ref={inputRef}
                className="input"
                value={name}
                onChange={(e) => {
                  setName(e.target.value);
                  setError(null);
                }}
                maxLength={60}
                placeholder="例如：2024 京都红叶"
                autoComplete="off"
                spellCheck={false}
                disabled={saving}
              />
            </label>
            {error && (
              <div className="form-error" role="alert">
                <AlertCircle size={16} />
                <span>{error}</span>
              </div>
            )}
            <div className="modal__actions">
              <button type="button" className="btn btn--ghost" onClick={onClose} disabled={saving}>
                取消
              </button>
              <button type="submit" className="btn btn--primary" disabled={saving || !changed || !trimmed}>
                {saving ? <Loader2 size={16} className="spin" /> : <Check size={16} />}
                {saving ? '正在改名…' : '保存名称'}
              </button>
            </div>
          </form>
        </div>
      </div>
    </Portal>
  );
}
