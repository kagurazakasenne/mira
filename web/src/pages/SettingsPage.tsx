import { useCallback, useEffect, useState, type FormEvent } from 'react';
import { Portal } from '../components/Portal';
import {
  AlertCircle,
  Check,
  Database,
  FolderOpen,
  Globe,
  HardDrive,
  Info,
  Loader2,
  Monitor,
  Moon,
  Plus,
  RefreshCw,
  Smartphone,
  Sparkles,
  Sun,
  Trash2,
  X,
} from 'lucide-react';
import { api } from '../api';
import { LogoMark } from '../components/Logo';
import { nativeBridge } from '../lib/native';
import { errorMessage, useAppData } from '../context/AppDataContext';
import { useTheme, type ThemeMode } from '../context/ThemeContext';
import { useToast } from '../context/ToastContext';
import { usePageVisible } from '../hooks/usePageVisible';
import {
  formatBytes,
  formatDateTime,
  formatDuration,
  formatRelativeTime,
  formatWallInterval,
} from '../lib/format';
import type { Library, ScanJob } from '../types';

// Presets in seconds: 2 / 5 / 10 / 30 minutes. Anything from 2 to 60 minutes
// can be entered in the custom field.
const INTERVALS = [120, 300, 600, 1800];
const MIN_INTERVAL_MIN = 2;
const MAX_INTERVAL_MIN = 60;

function phaseLabel(phase: string): string {
  switch (phase) {
    case 'walking':
      return '正在查看文件夹…';
    case 'indexing':
      return '正在生成缩略图与元数据…';
    case 'saving':
      return '正在保存索引…';
    case 'done':
      return '整理完成';
    case 'canceled':
      return '已停止整理';
    case 'error':
      return '整理出错';
    default:
      return '整理中…';
  }
}

function JobStats({ job }: { job: ScanJob }) {
  const parts: Array<[string, number]> = [
    ['新增', job.added],
    ['更新', job.updated],
    ['跳过', job.skipped],
    ['移除', job.removed],
    ['失败', job.failed],
  ];
  return (
    <div className="job-stats">
      {parts.map(([label, n]) => (
        <span key={label} className={`job-stat${label === '失败' && n > 0 ? ' is-warn' : ''}`}>
          {label} <strong>{n}</strong>
        </span>
      ))}
    </div>
  );
}

export function SettingsPage() {
  const { overview, scan, scanning, startScan, cancelScan, refresh, generation } = useAppData();
  const { mode, resolved, setMode } = useTheme();
  const toast = useToast();
  const visible = usePageVisible();
  const [viewers, setViewers] = useState<number | null>(null);
  const [savingInterval, setSavingInterval] = useState(false);
  const [customMin, setCustomMin] = useState('');
  const [addOpen, setAddOpen] = useState(false);
  const [libPath, setLibPath] = useState('');
  const [libName, setLibName] = useState('');
  const [addError, setAddError] = useState<string | null>(null);
  const [adding, setAdding] = useState(false);
  const [confirmLib, setConfirmLib] = useState<Library | null>(null);
  const [removing, setRemoving] = useState(false);
  const [portInput, setPortInput] = useState('');
  const [savingPort, setSavingPort] = useState(false);

  useEffect(() => {
    if (!visible) return undefined;
    let alive = true;
    const tick = async () => {
      try {
        const h = await api.health();
        if (alive) setViewers(h.active_viewers);
      } catch {
        /* ignore */
      }
    };
    void tick();
    const timer = window.setInterval(tick, 5000);
    return () => {
      alive = false;
      window.clearInterval(timer);
    };
  }, [visible, generation]);

  const libraries = overview?.libraries || [];
  const lastJob = scan || overview?.scan || null;
  const interval = overview?.settings.wall_interval_sec || 120;
  const port = overview?.settings.port || 0;
  const listenPort = overview?.settings.listen_port || 0;
  const direct = overview?.settings.direct ?? true;
  const browserPort = window.location.port
    ? Number(window.location.port)
    : window.location.protocol === 'https:'
      ? 443
      : 80;
  const portTrim = portInput.trim();
  const portNum = /^\d+$/.test(portTrim) ? Number(portTrim) : NaN;
  const portInRange = portNum >= 1 && portNum <= 65535;
  const portInvalid = portTrim !== '' && !portInRange;
  const portDiffers = portInRange && portNum !== port;
  const portMismatch = port > 0 && browserPort !== port;
  const intervalOptions = INTERVALS.includes(interval) ? INTERVALS : [...INTERVALS, interval].sort((a, b) => a - b);
  const cache = overview?.cache;
  const customTrim = customMin.trim();
  const customMinutes = /^\d+$/.test(customTrim) ? Number(customTrim) : NaN;
  const customSec = customMinutes * 60;
  const customInRange = customSec >= MIN_INTERVAL_MIN * 60 && customSec <= MAX_INTERVAL_MIN * 60;
  const customInvalid = customTrim !== '' && !customInRange;
  const customDiffers = customInRange && customSec !== interval;

  useEffect(() => {
    if (port > 0) setPortInput(String(port));
  }, [port]);

  const savePort = async (e: FormEvent) => {
    e.preventDefault();
    if (savingPort || !portDiffers) return;
    setSavingPort(true);
    try {
      const res = await api.updateSettings({ wall_interval_sec: interval, port: portNum });
      const nextPort = res.port || portNum;
      if (res.rebound) {
        if (bridge?.openServerPicker) {
          // Inside the Android app the origin changes, so let the native shell
          // reopen the server picker (discovery already announces the new port).
          toast(`端口已改为 ${nextPort}，请在连接页重新连接`, 'success');
          bridge.openServerPicker();
        } else {
          toast(`端口已改为 ${nextPort}，正在跳转到新地址…`, 'success');
          const next = `${window.location.protocol}//${window.location.hostname}:${nextPort}${window.location.pathname}${window.location.search}`;
          window.setTimeout(() => {
            window.location.href = next;
          }, 700);
        }
      } else {
        await refresh();
        setPortInput(String(nextPort));
        toast(`已保存，Android App 自动发现将使用端口 ${nextPort}`, 'success');
      }
    } catch (err) {
      toast(errorMessage(err), 'error');
    } finally {
      setSavingPort(false);
    }
  };

  const changeInterval = async (sec: number) => {
    if (savingInterval || sec === interval) return;
    setSavingInterval(true);
    try {
      await api.updateSettings({ wall_interval_sec: sec });
      await refresh();
      setCustomMin('');
      toast(`照片墙会每 ${formatWallInterval(sec)}换一批照片`, 'success');
    } catch (err) {
      toast(errorMessage(err), 'error');
    } finally {
      setSavingInterval(false);
    }
  };

  const onAddLibrary = async (e: FormEvent) => {
    e.preventDefault();
    if (adding) return;
    setAddError(null);
    if (!libPath.trim()) {
      setAddError('请填写容器内的照片库路径，例如 /photos2');
      return;
    }
    setAdding(true);
    try {
      const { library } = await api.addLibrary(libPath.trim(), libName.trim(), false);
      setLibPath('');
      setLibName('');
      setAddOpen(false);
      await refresh();
      toast(`已添加「${library.name}」，开始整理照片`, 'success');
      await startScan(library.id);
    } catch (err) {
      setAddError(errorMessage(err, '添加照片库失败'));
    } finally {
      setAdding(false);
    }
  };

  const onRemoveLibrary = async () => {
    if (!confirmLib || removing) return;
    setRemoving(true);
    try {
      await api.removeLibrary(confirmLib.id);
      toast('已移除索引与缓存，原始照片文件保持不动', 'success');
      setConfirmLib(null);
      await refresh();
    } catch (err) {
      toast(errorMessage(err), 'error');
    } finally {
      setRemoving(false);
    }
  };

  const closeConfirm = useCallback(() => {
    if (!removing) setConfirmLib(null);
  }, [removing]);

  useEffect(() => {
    if (!confirmLib) return undefined;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') closeConfirm();
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [confirmLib, closeConfirm]);

  if (!overview) return null;

  const bridge = nativeBridge();
  const appVersion = bridge?.getVersion?.() ?? '';
  const serverOrigin = bridge?.getServerUrl?.() || window.location.origin;

  return (
    <div className="page">
      <div className="page-head">
        <div>
          <div className="page-eyebrow">设置</div>
          <h1 className="page-title">让照片各就各位。</h1>
          <p className="page-desc">照片库、整理、照片墙节奏与外观，都在这里。</p>
        </div>
      </div>

      <div className="settings-stack">
        {/* 1. 照片库位置 */}
        <section className="card settings-card">
          <div className="settings-card__head">
            <div className="settings-icon">
              <HardDrive size={20} strokeWidth={1.8} />
            </div>
            <div>
              <h2>照片库位置</h2>
              <p>一个文件夹就是一个相册。照片留在原处，Mira 只读取它们，并在固态盘生成索引与缩略图。</p>
            </div>
          </div>

          <div className="lib-list">
            {libraries.length === 0 && (
              <div className="settings-empty">
                还没有照片库。请先在 docker-compose.yml 里挂载照片目录，再点击下方按钮添加。
              </div>
            )}
            {libraries.map((lib) => (
              <div key={lib.id} className="lib-row">
                <div className="lib-row__icon">
                  <FolderOpen size={18} strokeWidth={1.8} />
                </div>
                <div className="lib-row__main">
                  <div className="lib-row__name">
                    {lib.name}
                    {lib.is_default && <span className="tag">默认</span>}
                  </div>
                  <code className="lib-row__path">{lib.path}</code>
                  <div className="lib-row__meta">
                    {lib.last_scan_at ? `上次整理：${formatRelativeTime(lib.last_scan_at)}` : '尚未整理 · 点击右侧「整理」生成索引与缩略图'}
                  </div>
                </div>
                <div className="lib-row__actions">
                  <button
                    type="button"
                    className="btn btn--secondary btn--sm"
                    onClick={() => void startScan(lib.id)}
                    disabled={scanning}
                    title="只读取这个照片库，生成索引与缩略图"
                  >
                    <RefreshCw size={14} className={scanning ? 'spin' : ''} />
                    整理
                  </button>
                  <button
                    type="button"
                    className="icon-btn icon-btn--sm"
                    onClick={() => setConfirmLib(lib)}
                    disabled={scanning}
                    aria-label={`移除照片库 ${lib.name}`}
                    title="移除索引（不删除照片文件）"
                  >
                    <Trash2 size={16} strokeWidth={1.8} />
                  </button>
                </div>
              </div>
            ))}
          </div>

          {addOpen ? (
            <form className="lib-add" onSubmit={onAddLibrary}>
              <div className="form-grid">
                <label className="field">
                  <span className="field__label">容器内路径</span>
                  <input
                    className="input"
                    value={libPath}
                    onChange={(e) => {
                      setLibPath(e.target.value);
                      setAddError(null);
                    }}
                    placeholder="/photos2"
                    autoFocus
                    disabled={adding}
                  />
                </label>
                <label className="field">
                  <span className="field__label">显示名称（可选）</span>
                  <input
                    className="input"
                    value={libName}
                    onChange={(e) => setLibName(e.target.value)}
                    placeholder="例如：旅行备份"
                    disabled={adding}
                  />
                </label>
              </div>
              {addError && (
                <div className="form-error" role="alert">
                  <AlertCircle size={16} />
                  <span>{addError}</span>
                </div>
              )}
              <div className="lib-add__actions">
                <button
                  type="button"
                  className="btn btn--ghost"
                  onClick={() => {
                    setAddOpen(false);
                    setAddError(null);
                  }}
                  disabled={adding}
                >
                  取消
                </button>
                <button type="submit" className="btn btn--primary" disabled={adding}>
                  {adding ? <Loader2 size={16} className="spin" /> : <Plus size={16} />}
                  {adding ? '正在添加…' : '添加并整理'}
                </button>
              </div>
            </form>
          ) : (
            <div className="settings-card__footer">
              <button type="button" className="btn btn--secondary" onClick={() => setAddOpen(true)} disabled={scanning}>
                <Plus size={16} />
                添加照片库
              </button>
              <span className="settings-hint">支持多个目录；同一目录及其子目录不能重复添加</span>
            </div>
          )}

          <p className="settings-note">
            新增目录时，先在 <code>docker-compose.yml</code> 里挂载，例如 <code>- /vol1/1000/照片2:/photos2</code>，再填写容器内路径 <code>/photos2</code>。添加后会立即整理一次；如果只浏览不上传，可以加 <code>:ro</code> 只读挂载。移除照片库只会清掉 Mira 的索引与缓存，不会删除任何照片文件。
          </p>
        </section>

        {/* 2. 整理与索引 */}
        <section className="card settings-card">
          <div className="settings-card__head">
            <div className="settings-icon">
              <RefreshCw size={20} strokeWidth={1.8} />
            </div>
            <div>
              <h2>整理与索引</h2>
              <p>
                Mira 不会自动扫描：启动、待机、浏览与照片墙轮换都不读取机械盘。只有点击「整理」或上传照片时，才会访问照片目录。
              </p>
            </div>
          </div>

          {scanning && scan ? (
            <div className="scan-panel">
              <div className="scan-panel__head">
                <div>
                  <div className="scan-panel__title">
                    <Loader2 size={16} className="spin" />
                    {phaseLabel(scan.phase)}
                  </div>
                  <div className="scan-panel__sub">
                    {scan.library_names?.join('、') || '照片库'}
                    {scan.total > 0 ? ` · ${scan.processed}/${scan.total}` : ''}
                  </div>
                </div>
                <button type="button" className="btn btn--secondary btn--sm" onClick={() => void cancelScan()}>
                  停止整理
                </button>
              </div>
              <div className={`progress progress--lg${scan.total === 0 ? ' progress--indeterminate' : ''}`}>
                <span
                  className="progress__bar"
                  style={{ width: scan.total > 0 ? `${Math.round((scan.processed / scan.total) * 100)}%` : '35%' }}
                />
              </div>
              <JobStats job={scan} />
              {scan.current && <div className="scan-panel__current">{scan.current}</div>}
            </div>
          ) : lastJob ? (
            <div className="scan-panel scan-panel--summary">
              <div className="scan-panel__head">
                <div>
                  <div className="scan-panel__title">
                    {lastJob.phase === 'done' ? (
                      <span className="scan-ok">
                        <Check size={16} strokeWidth={2.4} />
                      </span>
                    ) : (
                      <AlertCircle size={16} />
                    )}
                    {phaseLabel(lastJob.phase)}
                  </div>
                  <div className="scan-panel__sub">
                    {lastJob.finished_at ? formatDateTime(lastJob.finished_at) : formatDateTime(lastJob.started_at)}
                    {lastJob.finished_at ? ` · 用时 ${formatDuration(lastJob.started_at, lastJob.finished_at)}` : ''}
                    {lastJob.total > 0 ? ` · 扫描 ${lastJob.total} 张` : ''}
                  </div>
                </div>
              </div>
              <JobStats job={lastJob} />
              {lastJob.errors && lastJob.errors.length > 0 && (
                <div className="job-errors">
                  {lastJob.errors.slice(0, 4).map((msg, i) => (
                    <div key={i} className="job-errors__row">
                      <AlertCircle size={14} />
                      <span>{msg}</span>
                    </div>
                  ))}
                </div>
              )}
            </div>
          ) : (
            <div className="settings-empty">
              还没有整理过。点击下方「整理全部照片库」，Mira 会遍历一次照片目录，为每张照片生成缩略图、预览图与拍摄信息索引。
            </div>
          )}

          <div className="settings-card__footer">
            <button
              type="button"
              className="btn btn--primary"
              onClick={() => void startScan()}
              disabled={scanning || libraries.length === 0}
            >
              {scanning ? <Loader2 size={16} className="spin" /> : <RefreshCw size={16} />}
              {scanning ? '正在整理…' : '整理全部照片库'}
            </button>
            <span className="settings-hint">已整理过的照片按大小与修改时间跳过，不会重复读取；在外部增删文件夹后点一次即可同步</span>
          </div>
        </section>

        {/* 3. 照片墙 */}
        <section className="card settings-card">
          <div className="settings-card__head">
            <div className="settings-icon">
              <Sparkles size={20} strokeWidth={1.8} />
            </div>
            <div>
              <h2>照片墙</h2>
              <p>主页的随机拼贴照片墙，像电子相框一样安静地停在画面上。只在有人观看时计时，最后一位访客离开后计时器立即停止。</p>
            </div>
          </div>

          <div className="setting-row">
            <div className="setting-row__text">
              <div className="setting-row__label">轮换间隔</div>
              <div className="setting-row__desc">
                每批照片停留多久后，随机换成下一批。最短 2 分钟，最长 60 分钟，也可以直接填一个自定义分钟数。
              </div>
            </div>
            <div className="interval-picker">
              <div className="segmented" role="group" aria-label="照片墙轮换间隔">
                {intervalOptions.map((sec) => (
                  <button
                    key={sec}
                    type="button"
                    aria-pressed={interval === sec}
                    onClick={() => void changeInterval(sec)}
                    disabled={savingInterval}
                  >
                    {formatWallInterval(sec)}
                  </button>
                ))}
              </div>
              <form
                className="interval-custom"
                onSubmit={(e) => {
                  e.preventDefault();
                  if (customDiffers) void changeInterval(customSec);
                }}
              >
                <input
                  className={`input interval-custom__input${customInvalid ? ' is-invalid' : ''}`}
                  type="number"
                  inputMode="numeric"
                  min={MIN_INTERVAL_MIN}
                  max={MAX_INTERVAL_MIN}
                  step={1}
                  value={customMin}
                  onChange={(e) => setCustomMin(e.target.value)}
                  placeholder="自定义"
                  aria-label={`自定义轮换间隔，${MIN_INTERVAL_MIN} 到 ${MAX_INTERVAL_MIN} 分钟`}
                  aria-invalid={customInvalid}
                  disabled={savingInterval}
                />
                <span className="interval-custom__unit">分钟</span>
                <button type="submit" className="btn btn--secondary btn--sm" disabled={savingInterval || !customDiffers}>
                  应用
                </button>
              </form>
              {customInvalid && (
                <span className="interval-custom__hint" role="alert">
                  请输入 {MIN_INTERVAL_MIN}–{MAX_INTERVAL_MIN} 之间的整数分钟
                </span>
              )}
            </div>
          </div>

          <div className="setting-row">
            <div className="setting-row__text">
              <div className="setting-row__label">当前状态</div>
              <div className="setting-row__desc">
                {viewers === null
                  ? '正在读取观看状态…'
                  : viewers > 0
                    ? `${viewers} 人正在观看照片墙，轮换计时器运行中`
                    : '当前无人观看，轮换计时器已停止，不读盘也不空转'}
              </div>
            </div>
            <span className={`status-chip${viewers ? ' is-live' : ''}`}>
              <span className="live-dot" />
              {viewers ? '运行中' : '已停止'}
            </span>
          </div>

          <p className="settings-note">
            轮换默认每 2 分钟一次，可在上面调整为 2–60 分钟。轮换只读取固态盘里的 1600px 预览缓存，不访问机械盘。暂停、切到后台、打开照片预览或离开照片墙页面，都会让浏览器断开连接；没有观看者时服务端不会保留任何计时器。
          </p>
        </section>

        {/* 4. 服务端口 */}
        <section className="card settings-card">
          <div className="settings-card__head">
            <div className="settings-icon">
              <Globe size={20} strokeWidth={1.8} />
            </div>
            <div>
              <h2>服务端口</h2>
              <p>浏览器和 Android App 访问 Mira 时使用的端口。Android App 自动发现会实时收到这里设置的端口号，改完不需要重建容器。</p>
            </div>
          </div>

          <div className="setting-row">
            <div className="setting-row__text">
              <div className="setting-row__label">端口号</div>
              <div className="setting-row__desc">
                {direct
                  ? 'Mira 直接监听这个端口：保存后立即切换到新端口，当前页面会自动跳转到新地址，旧端口随即关闭。'
                  : `Mira 在容器内监听 ${listenPort || '—'}，对外由端口映射提供访问。这里填浏览器访问用的端口（默认 8686）：保存后 App 自动发现立即生效；如果同时改了端口映射，请把 docker-compose.yml 的映射改成一致（如 8687:8080），旧端口将不再被自动发现。`}
              </div>
            </div>
            <form className="port-form" onSubmit={(e) => void savePort(e)}>
              <input
                className={`input port-form__input${portInvalid ? ' is-invalid' : ''}`}
                type="number"
                inputMode="numeric"
                min={1}
                max={65535}
                step={1}
                value={portInput}
                onChange={(e) => setPortInput(e.target.value)}
                placeholder="8686"
                aria-label="服务端口号，1 到 65535"
                aria-invalid={portInvalid}
                disabled={savingPort}
              />
              <button type="submit" className="btn btn--secondary btn--sm" disabled={savingPort || !portDiffers}>
                {savingPort ? <Loader2 size={14} className="spin" /> : <Check size={14} />}
                保存
              </button>
            </form>
          </div>
          {portInvalid && (
            <span className="port-form__hint" role="alert">
              请输入 1–65535 之间的整数端口号
            </span>
          )}
          {!portInvalid && portMismatch && (
            <span className="port-form__hint is-warn">
              当前页面是通过端口 {browserPort} 访问的，与设置的 {port} 不一致；如果这是新的端口映射，把端口号改成 {browserPort} 再保存即可。
            </span>
          )}

          <p className="settings-note">
            当前访问地址：<code>{window.location.origin}</code>。端口号保存在索引里，重启后依然有效；设置了环境变量 <code>MIRA_DISCOVERY_HTTP_PORT</code> 时以这里保存的值为准，把端口改回默认值即恢复跟随环境变量。
          </p>
        </section>

        {/* 5. 外观 */}
        <section className="card settings-card">
          <div className="settings-card__head">
            <div className="settings-icon">
              <Sun size={20} strokeWidth={1.8} />
            </div>
            <div>
              <h2>外观</h2>
              <p>跟随系统，或固定为浅色 / 深色。当前显示为{resolved === 'dark' ? '深色' : '浅色'}。</p>
            </div>
          </div>
          <div className="setting-row">
            <div className="setting-row__text">
              <div className="setting-row__label">主题</div>
              <div className="setting-row__desc">松石青主色会随外观自动调整明度，保证可读性</div>
            </div>
            <div className="segmented segmented--icons" role="group" aria-label="外观主题">
              {(
                [
                  ['light', '浅色', Sun],
                  ['dark', '深色', Moon],
                  ['auto', '跟随系统', Monitor],
                ] as Array<[ThemeMode, string, typeof Sun]>
              ).map(([value, label, Icon]) => (
                <button
                  key={value}
                  type="button"
                  aria-pressed={mode === value}
                  onClick={() => setMode(value)}
                >
                  <Icon size={14} strokeWidth={1.9} />
                  {label}
                </button>
              ))}
            </div>
          </div>
        </section>

        {/* 6. 存储与缓存 */}
        <section className="card settings-card">
          <div className="settings-card__head">
            <div className="settings-icon">
              <Database size={20} strokeWidth={1.8} />
            </div>
            <div>
              <h2>存储与缓存</h2>
              <p>索引和缩略图都在数据目录里，请把数据目录放在固态盘。原图始终留在照片库，Mira 不会修改它们。</p>
            </div>
          </div>

          {cache && (
            <>
              <div className="stat-grid">
                <div className="stat">
                  <span className="stat__label">照片</span>
                  <strong className="stat__value">{overview.photo_count}</strong>
                  <span className="stat__unit">张</span>
                </div>
                <div className="stat">
                  <span className="stat__label">相册</span>
                  <strong className="stat__value">{overview.album_count}</strong>
                  <span className="stat__unit">个</span>
                </div>
                <div className="stat">
                  <span className="stat__label">地点</span>
                  <strong className="stat__value">{overview.location_count}</strong>
                  <span className="stat__unit">个</span>
                </div>
                <div className="stat">
                  <span className="stat__label">缩略图缓存</span>
                  <strong className="stat__value">{formatBytes(cache.thumb_bytes)}</strong>
                </div>
                <div className="stat">
                  <span className="stat__label">预览缓存</span>
                  <strong className="stat__value">{formatBytes(cache.preview_bytes)}</strong>
                </div>
                <div className="stat">
                  <span className="stat__label">索引文件</span>
                  <strong className="stat__value">{formatBytes(cache.index_bytes)}</strong>
                </div>
              </div>
              <div className="path-row">
                <span>数据目录</span>
                <code>{overview.data_dir}</code>
              </div>
            </>
          )}
        </section>

        {/* 7. Android App（只在 App 内显示） */}
        {bridge && (
          <section className="card settings-card app-card">
            <div className="settings-card__head">
              <div className="settings-icon">
                <Smartphone size={20} strokeWidth={1.8} />
              </div>
              <div>
                <h2>Android App</h2>
                <p>当前在 Mira 手机 App 里打开，通过局域网直接连接这台服务器。</p>
              </div>
            </div>
            <div className="app-info">
              <div className="app-info__row">
                <span>服务器地址</span>
                <code>{serverOrigin}</code>
              </div>
              <div className="app-info__row">
                <span>App 版本</span>
                <span>{appVersion ? `Android ${appVersion}` : '—'}</span>
              </div>
            </div>
            <div className="settings-card__footer">
              <button
                type="button"
                className="btn btn--secondary btn--sm"
                onClick={() => bridge.openServerPicker()}
              >
                <RefreshCw size={14} />
                更换服务器
              </button>
              <span className="settings-hint">换一台运行 Mira 的设备，或重新搜索局域网。</span>
            </div>
          </section>
        )}

        {/* 7. 关于 */}
        <section className="card settings-card about-card">
          <LogoMark size={46} />
          <div>
            <div className="about-card__title">
              Mira <span>·</span> 弥光相册
            </div>
            <div className="about-card__meta">版本 {overview.version} · Go 单体 + 内嵌前端</div>
            <p className="about-card__desc">
              把照片留在机械盘，把安静留给 NAS。索引与缩略图常驻固态盘，照片墙按访客驱动轮换，平时不打扰任何一块硬盘。
            </p>
          </div>
        </section>
      </div>

      {confirmLib && (
        <Portal>
        <div
          className="modal-backdrop"
          onMouseDown={(e) => {
            if (e.target === e.currentTarget) closeConfirm();
          }}
        >
          <div className="modal confirm-modal" role="dialog" aria-modal="true" aria-label="移除照片库">
            <div className="modal__head">
              <div>
                <h2 className="modal__title">移除「{confirmLib.name}」？</h2>
                <p className="modal__subtitle">
                  只会从 Mira 移除索引和固态盘缩略图缓存，<strong>不会删除照片库里的任何原始文件</strong>。之后可以重新添加并整理。
                </p>
              </div>
              <button type="button" className="icon-btn" onClick={closeConfirm} aria-label="关闭" disabled={removing}>
                <X size={19} />
              </button>
            </div>
            <div className="confirm-path">
              <Info size={15} />
              <code>{confirmLib.path}</code>
            </div>
            <div className="modal__actions">
              <button type="button" className="btn btn--ghost" onClick={closeConfirm} disabled={removing}>
                取消
              </button>
              <button type="button" className="btn btn--danger" onClick={() => void onRemoveLibrary()} disabled={removing}>
                {removing ? <Loader2 size={16} className="spin" /> : <Trash2 size={16} />}
                {removing ? '正在移除…' : '移除索引'}
              </button>
            </div>
          </div>
        </div>
        </Portal>
      )}
    </div>
  );
}
