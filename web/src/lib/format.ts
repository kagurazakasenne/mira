const WEEKDAYS = ['星期日', '星期一', '星期二', '星期三', '星期四', '星期五', '星期六'];
const CHINESE_MONTHS = ['一月', '二月', '三月', '四月', '五月', '六月', '七月', '八月', '九月', '十月', '十一月', '十二月'];

const pad2 = (n: number) => String(n).padStart(2, '0');

export function formatDateParts(ts: number) {
  const d = new Date(ts * 1000);
  return {
    year: d.getFullYear(),
    month: d.getMonth() + 1,
    day: d.getDate(),
    weekday: WEEKDAYS[d.getDay()],
    time: `${pad2(d.getHours())}:${pad2(d.getMinutes())}`,
    hour: d.getHours(),
  };
}

export function formatDateShort(ts: number): string {
  const d = new Date(ts * 1000);
  return `${d.getFullYear()}.${pad2(d.getMonth() + 1)}.${pad2(d.getDate())}`;
}

export function formatClock(now: Date): string {
  return `${pad2(now.getHours())}:${pad2(now.getMinutes())}`;
}

export function formatClockDate(now: Date): string {
  return `${now.getMonth() + 1}月${now.getDate()}日 ${WEEKDAYS[now.getDay()]}`;
}

export function formatMonthCN(month: number): string {
  return CHINESE_MONTHS[Math.max(0, Math.min(11, month - 1))];
}

export function formatYearRange(min?: number, max?: number): string {
  if (!min || !max) return '';
  if (min === max) return `${min}年`;
  return `${min} – ${max}`;
}

export function formatBytes(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes <= 0) return '0 B';
  if (bytes < 1024) return `${bytes} B`;
  const kb = bytes / 1024;
  if (kb < 1024) return `${kb.toFixed(kb < 10 ? 1 : 0)} KB`;
  const mb = kb / 1024;
  if (mb < 1024) return `${mb.toFixed(mb < 10 ? 1 : 0)} MB`;
  const gb = mb / 1024;
  return `${gb.toFixed(2)} GB`;
}

export function formatRelativeTime(ts?: number): string {
  if (!ts) return '';
  const diff = Date.now() - ts * 1000;
  if (diff < 60_000) return '刚刚';
  if (diff < 3_600_000) return `${Math.floor(diff / 60_000)} 分钟前`;
  if (diff < 86_400_000) return `${Math.floor(diff / 3_600_000)} 小时前`;
  if (diff < 7 * 86_400_000) return `${Math.floor(diff / 86_400_000)} 天前`;
  const d = new Date(ts * 1000);
  return `${d.getFullYear()}年${d.getMonth() + 1}月${d.getDate()}日`;
}

export function formatDateTime(ts: number): string {
  const d = new Date(ts * 1000);
  return `${d.getFullYear()}年${d.getMonth() + 1}月${d.getDate()}日 ${pad2(d.getHours())}:${pad2(d.getMinutes())}`;
}

export function formatCoords(lat: number, lon: number): string {
  const ns = lat >= 0 ? 'N' : 'S';
  const ew = lon >= 0 ? 'E' : 'W';
  return `${Math.abs(lat).toFixed(4)}°${ns}, ${Math.abs(lon).toFixed(4)}°${ew}`;
}

export function formatDuration(startedAt?: number, finishedAt?: number): string {
  if (!startedAt || !finishedAt) return '';
  const s = Math.max(0, finishedAt - startedAt);
  if (s < 60) return `${s} 秒`;
  const m = Math.floor(s / 60);
  const rest = s % 60;
  return rest ? `${m} 分 ${rest} 秒` : `${m} 分钟`;
}

/** Wall rotation interval: whole minutes read best ("2 分钟"); seconds only as a fallback. */
export function formatWallInterval(sec: number): string {
  if (!Number.isFinite(sec) || sec <= 0) return '2 分钟';
  if (sec < 60) return `${Math.round(sec)} 秒`;
  const minutes = sec / 60;
  if (Number.isInteger(minutes)) return `${minutes} 分钟`;
  return `${minutes.toFixed(1)} 分钟`;
}

