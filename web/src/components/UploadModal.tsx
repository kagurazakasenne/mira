import { useCallback, useEffect, useMemo, useRef, useState, type DragEvent, type FormEvent } from 'react';
import {
  AlertCircle,
  CheckCircle2,
  Clock,
  FolderPlus,
  ImagePlus,
  Loader2,
  Trash2,
  Upload,
  X,
} from 'lucide-react';
import { api, uploadPhoto } from '../api';
import { Portal } from './Portal';
import { errorMessage, useAppData } from '../context/AppDataContext';
import { useToast } from '../context/ToastContext';
import { formatBytes } from '../lib/format';
import type { AlbumView, Library } from '../types';

const SUPPORTED_EXT = new Set(['jpg', 'jpeg', 'png', 'webp', 'gif', 'bmp', 'tif', 'tiff']);
const MAX_FILES = 300;

type ItemStatus = 'pending' | 'uploading' | 'processing' | 'done' | 'error';

interface UploadItem {
  key: string;
  file: File;
  progress: number;
  status: ItemStatus;
  error?: string;
}

interface UploadModalProps {
  mode: 'create' | 'add';
  album?: AlbumView;
  libraries?: Library[];
  defaultLibraryId?: string;
  initialFiles?: File[];
  onClose: () => void;
  onDone: (albumId: string) => void;
  onChanged: () => void;
}

let seq = 0;
const nextKey = () => `u${++seq}`;

function isSupported(file: File): boolean {
  const ext = file.name.split('.').pop()?.toLowerCase() || '';
  return SUPPORTED_EXT.has(ext);
}

function makeItems(files: File[]): UploadItem[] {
  return files.map((file) => ({ key: nextKey(), file, progress: 0, status: 'pending' as ItemStatus }));
}

function validateName(name: string): string | null {
  const v = name.trim();
  if (!v) return '请给相册起个名字';
  if (v === '.' || v === '..' || v.startsWith('.')) return '相册名称不能以点号开头';
  if (v.endsWith('.')) return '相册名称不能以点号结尾';
  if ([...v].length > 60) return '相册名称不能超过 60 个字';
  if (/[\/\\:*?"<>|]/.test(v) || /[\u0000-\u001f]/.test(v)) return '相册名称不能包含 / \\ : * ? " < > | 等字符';
  return null;
}

export function UploadModal({
  mode,
  album,
  libraries = [],
  defaultLibraryId,
  initialFiles = [],
  onClose,
  onDone,
  onChanged,
}: UploadModalProps) {
  const toast = useToast();
  const { refresh } = useAppData();
  const [name, setName] = useState('');
  const [libraryId, setLibraryId] = useState<string>(() => {
    if (defaultLibraryId) return defaultLibraryId;
    const def = libraries.find((l) => l.is_default) || libraries[0];
    return def?.id || '';
  });
  const [items, setItems] = useState<UploadItem[]>(() => makeItems(initialFiles.filter(isSupported)));
  const [phase, setPhase] = useState<'form' | 'uploading' | 'done'>('form');
  const [dragOver, setDragOver] = useState(false);
  const [formError, setFormError] = useState<string | null>(null);
  const [canceled, setCanceled] = useState(false);
  const [createdAlbum, setCreatedAlbum] = useState<AlbumView | null>(null);
  const inputRef = useRef<HTMLInputElement | null>(null);
  const abortRef = useRef<AbortController | null>(null);
  const itemsRef = useRef(items);
  itemsRef.current = items;
  const dragDepth = useRef(0);

  const albumId = createdAlbum?.id || album?.id || '';
  const selectedLibrary = libraries.find((l) => l.id === libraryId);
  const totalBytes = useMemo(() => items.reduce((sum, it) => sum + it.file.size, 0), [items]);
  const uploadedBytes = useMemo(
    () => items.reduce((sum, it) => sum + it.file.size * (it.status === 'done' ? 1 : Math.min(1, it.progress)), 0),
    [items],
  );
  const overall = totalBytes > 0 ? Math.min(100, Math.round((uploadedBytes / totalBytes) * 100)) : 0;
  const doneCount = items.filter((it) => it.status === 'done').length;
  const errorCount = items.filter((it) => it.status === 'error').length;
  const pendingCount = items.filter((it) => it.status === 'pending' || it.status === 'error').length;
  const busy = phase === 'uploading';

  useEffect(() => {
    const prev = document.body.style.overflow;
    document.body.style.overflow = 'hidden';
    return () => {
      document.body.style.overflow = prev;
    };
  }, []);

  const cancelUpload = useCallback(() => {
    abortRef.current?.abort();
  }, []);

  const handleClose = useCallback(() => {
    if (phase === 'uploading') {
      cancelUpload();
      return;
    }
    onClose();
  }, [phase, cancelUpload, onClose]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault();
        handleClose();
      }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [handleClose]);

  const addFiles = useCallback(
    (incoming: File[]) => {
      if (phase !== 'form') return;
      const valid = incoming.filter(isSupported);
      const ignored = incoming.length - valid.length;
      const current = itemsRef.current;
      const seen = new Set(current.map((it) => `${it.file.name}:${it.file.size}:${it.file.lastModified}`));
      const next = [...current];
      let duplicates = 0;
      let overflow = 0;
      for (const file of valid) {
        const sig = `${file.name}:${file.size}:${file.lastModified}`;
        if (seen.has(sig)) {
          duplicates += 1;
          continue;
        }
        if (next.length >= MAX_FILES) {
          overflow += 1;
          continue;
        }
        seen.add(sig);
        next.push({ key: nextKey(), file, progress: 0, status: 'pending' });
      }
      if (next.length !== current.length) {
        itemsRef.current = next;
        setItems(next);
      }
      if (ignored > 0) toast(`已忽略 ${ignored} 个不支持的格式`, 'error');
      if (duplicates > 0) toast(`已跳过 ${duplicates} 个重复文件`, 'default');
      if (overflow > 0) toast(`一次最多上传 ${MAX_FILES} 张，已忽略多余文件`, 'error');
      setFormError(null);
    },
    [phase, toast],
  );

  const onDrop = (e: DragEvent<HTMLDivElement>) => {
    e.preventDefault();
    e.stopPropagation();
    dragDepth.current = 0;
    setDragOver(false);
    if (phase !== 'form') return;
    addFiles(Array.from(e.dataTransfer.files || []));
  };
  const onDragEnter = (e: DragEvent<HTMLDivElement>) => {
    e.preventDefault();
    if (phase !== 'form') return;
    dragDepth.current += 1;
    setDragOver(true);
  };
  const onDragLeave = (e: DragEvent<HTMLDivElement>) => {
    e.preventDefault();
    dragDepth.current = Math.max(0, dragDepth.current - 1);
    if (dragDepth.current === 0) setDragOver(false);
  };

  const runUploads = useCallback(
    async (targetAlbumId: string, queue: UploadItem[]) => {
      const controller = new AbortController();
      abortRef.current = controller;
      let changed = false;
      for (const item of queue) {
        if (controller.signal.aborted) break;
        const key = item.key;
        setItems((prev) =>
          prev.map((it) => (it.key === key ? { ...it, status: 'uploading', progress: 0, error: undefined } : it)),
        );
        try {
          await uploadPhoto(targetAlbumId, item.file, {
            signal: controller.signal,
            onProgress: (loaded, total) => {
              const ratio = total > 0 ? Math.min(1, loaded / total) : 0;
              setItems((prev) =>
                prev.map((it) =>
                  it.key === key
                    ? { ...it, progress: ratio, status: ratio >= 1 ? 'processing' : 'uploading' }
                    : it,
                ),
              );
            },
          });
          changed = true;
          setItems((prev) =>
            prev.map((it) => (it.key === key ? { ...it, status: 'done', progress: 1, error: undefined } : it)),
          );
        } catch (err) {
          if (err instanceof DOMException && err.name === 'AbortError') {
            setItems((prev) =>
              prev.map((it) => (it.key === key && it.status !== 'done' ? { ...it, status: 'pending', progress: 0 } : it)),
            );
            break;
          }
          setItems((prev) =>
            prev.map((it) =>
              it.key === key ? { ...it, status: 'error', error: errorMessage(err, '上传失败') } : it,
            ),
          );
        }
      }
      abortRef.current = null;
      const aborted = controller.signal.aborted;
      setCanceled(aborted);
      setPhase('done');
      if (changed) {
        onChanged();
        void refresh();
      }
    },
    [onChanged, refresh],
  );

  const startUpload = async () => {
    if (busy) return;
    setFormError(null);
    let targetId = albumId;
    let created = createdAlbum;
    if (mode === 'create' && !created) {
      const err = validateName(name);
      if (err) {
        setFormError(err);
        return;
      }
      if (!libraryId) {
        setFormError('还没有可用的照片库，请先在设置中添加照片库位置');
        return;
      }
      try {
        created = await api.createAlbum(name.trim(), libraryId);
        setCreatedAlbum(created);
        targetId = created.id;
        onChanged();
      } catch (e) {
        setFormError(errorMessage(e, '创建相册失败'));
        return;
      }
    }
    if (!targetId) {
      setFormError('相册不存在，请关闭后重试');
      return;
    }
    if (items.length === 0) {
      if (mode === 'create') {
        onDone(targetId);
      } else {
        // The primary button reads "选择照片" in this state: open the picker.
        inputRef.current?.click();
      }
      return;
    }
    setPhase('uploading');
    setCanceled(false);
    await runUploads(targetId, items);
  };

  const onSubmit = (e: FormEvent) => {
    e.preventDefault();
    void startUpload();
  };

  const resume = async () => {
    const queue = itemsRef.current.filter((it) => it.status !== 'done');
    if (queue.length === 0 || !albumId) return;
    setCanceled(false);
    setPhase('uploading');
    await runUploads(albumId, queue);
  };

  const removeItem = (key: string) => {
    if (busy) return;
    setItems((prev) => prev.filter((it) => it.key !== key));
  };

  const primaryDoneLabel = pendingCount > 0 && canceled ? '继续上传' : mode === 'create' ? '查看相册' : '完成';
  const onDoneClick = () => {
    if (pendingCount > 0 && canceled) {
      void resume();
    } else if (albumId) {
      onDone(albumId);
    } else {
      onClose();
    }
  };

  const title = mode === 'create' ? '新建相册' : `添加照片到「${album?.name || ''}」`;
  const subtitle =
    mode === 'create'
      ? '相册就是照片库里的一个文件夹，创建后可以继续往里面拖照片。'
      : '照片会直接写入这个相册文件夹，并立刻出现在这里。';

  return (
    <Portal>
    <div
      className="modal-backdrop"
      onMouseDown={(e) => {
        if (e.target === e.currentTarget && phase !== 'uploading') handleClose();
      }}
    >
      <div className="modal upload-modal" role="dialog" aria-modal="true" aria-label={title}>
        <div className="modal__head">
          <div>
            <h2 className="modal__title">{title}</h2>
            <p className="modal__subtitle">{subtitle}</p>
          </div>
          <button
            type="button"
            className="icon-btn"
            onClick={handleClose}
            aria-label={phase === 'uploading' ? '取消上传' : '关闭'}
          >
            <X size={19} />
          </button>
        </div>

        {phase === 'form' && (
          <form className="upload-form" onSubmit={onSubmit}>
            {mode === 'create' && (
              <div className="form-grid">
                <label className="field">
                  <span className="field__label">相册名称</span>
                  <input
                    className="input"
                    value={name}
                    onChange={(e) => {
                      setName(e.target.value);
                      setFormError(null);
                    }}
                    placeholder="例如：京都的秋天"
                    maxLength={60}
                    autoFocus
                    disabled={busy}
                  />
                </label>
                <label className="field">
                  <span className="field__label">保存到照片库</span>
                  {libraries.length > 1 ? (
                    <select
                      className="input"
                      value={libraryId}
                      onChange={(e) => setLibraryId(e.target.value)}
                      disabled={busy}
                    >
                      {libraries.map((l) => (
                        <option key={l.id} value={l.id}>
                          {l.name} · {l.path}
                        </option>
                      ))}
                    </select>
                  ) : (
                    <div className="input input--static" title={selectedLibrary?.path}>
                      {selectedLibrary ? `${selectedLibrary.name} · ${selectedLibrary.path}` : '尚未添加照片库'}
                    </div>
                  )}
                </label>
              </div>
            )}

            <div
              className={`dropzone${dragOver ? ' is-dragover' : ''}`}
              onClick={() => inputRef.current?.click()}
              onDragEnter={onDragEnter}
              onDragOver={(e) => {
                e.preventDefault();
                e.stopPropagation();
              }}
              onDragLeave={onDragLeave}
              onDrop={onDrop}
              role="button"
              tabIndex={0}
              onKeyDown={(e) => {
                if (e.key === 'Enter' || e.key === ' ') {
                  e.preventDefault();
                  inputRef.current?.click();
                }
              }}
            >
              <div className="dropzone__icon">
                {dragOver ? <Upload size={22} strokeWidth={1.9} /> : <ImagePlus size={22} strokeWidth={1.9} />}
              </div>
              <div className="dropzone__title">{dragOver ? '松开鼠标，把照片放进相册' : '拖拽照片到这里，或点击选择'}</div>
              <div className="dropzone__hint">支持 JPG / PNG / WebP / GIF / BMP / TIFF · 可一次选择多张</div>
              <input
                ref={inputRef}
                type="file"
                accept="image/jpeg,image/png,image/webp,image/gif,image/bmp,image/tiff,.jpg,.jpeg,.png,.webp,.gif,.bmp,.tif,.tiff"
                multiple
                hidden
                onChange={(e) => {
                  addFiles(Array.from(e.target.files || []));
                  e.target.value = '';
                }}
              />
            </div>

            {items.length > 0 && (
              <div className="upload-selection">
                <div className="upload-selection__head">
                  <span>
                    已选择 <strong>{items.length}</strong> 张 · {formatBytes(totalBytes)}
                  </span>
                  <button type="button" className="link-btn" onClick={() => setItems([])}>
                    清空
                  </button>
                </div>
                <ul className="file-list file-list--compact">
                  {items.map((it) => (
                    <li key={it.key} className="file-row">
                      <span className="file-row__name" title={it.file.name}>
                        {it.file.name}
                      </span>
                      <span className="file-row__size">{formatBytes(it.file.size)}</span>
                      <button
                        type="button"
                        className="icon-btn icon-btn--xs"
                        onClick={() => removeItem(it.key)}
                        aria-label={`移除 ${it.file.name}`}
                      >
                        <Trash2 size={14} />
                      </button>
                    </li>
                  ))}
                </ul>
              </div>
            )}

            {formError && (
              <div className="form-error" role="alert">
                <AlertCircle size={16} />
                <span>{formError}</span>
              </div>
            )}

            <div className="modal__actions">
              <button type="button" className="btn btn--ghost" onClick={onClose}>
                取消
              </button>
              <button type="submit" className="btn btn--primary" disabled={busy}>
                {mode === 'create' ? (
                  <>
                    <FolderPlus size={16} />
                    {items.length > 0 ? `创建并上传 ${items.length} 张` : '创建空相册'}
                  </>
                ) : (
                  <>
                    <Upload size={16} />
                    {items.length > 0 ? `上传 ${items.length} 张照片` : '选择照片'}
                  </>
                )}
              </button>
            </div>
          </form>
        )}

        {phase !== 'form' && (
          <div className="upload-progress-view">
            <div className="upload-overall">
              <div className="upload-overall__head">
                <span className="upload-overall__title">
                  {phase === 'uploading'
                    ? `正在上传 ${doneCount}/${items.length}`
                    : canceled
                      ? '已取消上传'
                      : errorCount > 0
                        ? `上传完成，${errorCount} 张失败`
                        : '全部上传完成'}
                </span>
                <span className="upload-overall__pct">{phase === 'uploading' ? `${overall}%` : ''}</span>
              </div>
              <div className="progress progress--lg">
                <span
                  className={`progress__bar${phase === 'done' && errorCount === 0 && !canceled ? ' is-complete' : ''}`}
                  style={{ width: `${phase === 'done' && !canceled && errorCount === 0 ? 100 : overall}%` }}
                />
              </div>
              <div className="upload-overall__meta">
                {phase === 'uploading'
                  ? '上传完成后还会生成固态盘缩略图，请保持页面打开'
                  : canceled
                    ? '已经完成的照片已保存到相册，未完成的可以继续上传'
                    : errorCount > 0
                      ? '失败的文件可以重试，或检查文件是否损坏、格式是否受支持'
                      : '照片已经出现在相册里了'}
              </div>
            </div>

            <ul className="file-list file-list--progress">
              {items.map((it) => {
                const pct = Math.round((it.status === 'done' ? 1 : it.progress) * 100);
                return (
                  <li key={it.key} className={`file-row file-row--progress is-${it.status}`}>
                    <span className="file-row__status">
                      {it.status === 'done' ? (
                        <CheckCircle2 size={17} />
                      ) : it.status === 'error' ? (
                        <AlertCircle size={17} />
                      ) : it.status === 'uploading' || it.status === 'processing' ? (
                        <Loader2 size={17} className="spin" />
                      ) : (
                        <Clock size={16} />
                      )}
                    </span>
                    <div className="file-row__main">
                      <div className="file-row__top">
                        <span className="file-row__name" title={it.file.name}>
                          {it.file.name}
                        </span>
                        <span className="file-row__status-text">
                          {it.status === 'done'
                            ? '已完成'
                            : it.status === 'error'
                              ? it.error || '上传失败'
                              : it.status === 'processing'
                                ? '正在生成缩略图…'
                                : it.status === 'uploading'
                                  ? `上传中 ${pct}%`
                                  : '等待上传'}
                        </span>
                      </div>
                      <div className="progress progress--sm">
                        <span
                          className={`progress__bar${it.status === 'done' ? ' is-complete' : ''}${it.status === 'error' ? ' is-error' : ''}`}
                          style={{ width: `${it.status === 'pending' ? 0 : pct}%` }}
                        />
                      </div>
                    </div>
                  </li>
                );
              })}
            </ul>

            <div className="modal__actions">
              {phase === 'uploading' ? (
                <>
                  <span className="modal__hint">关闭页面会中断未完成的上传</span>
                  <button type="button" className="btn btn--ghost" onClick={cancelUpload}>
                    取消上传
                  </button>
                </>
              ) : (
                <>
                  <button type="button" className="btn btn--ghost" onClick={onClose}>
                    关闭
                  </button>
                  <button type="button" className="btn btn--primary" onClick={onDoneClick}>
                    {primaryDoneLabel}
                  </button>
                </>
              )}
            </div>
          </div>
        )}
      </div>
    </div>
    </Portal>
  );
}
