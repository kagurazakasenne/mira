import { useCallback, useEffect, useRef, useState } from 'react';
import { api, photoPreview } from '../api';
import type { PhotoCard, WallPayload } from '../types';

export type WallStatus = 'idle' | 'connecting' | 'live' | 'error';

/** The wall never rotates faster than once every two minutes. */
export const MIN_WALL_INTERVAL = 120;

interface WallState {
  items: PhotoCard[];
  interval: number;
  status: WallStatus;
}

function preload(items: PhotoCard[]): Promise<void> {
  if (items.length === 0) return Promise.resolve();
  return new Promise((resolve) => {
    let left = items.length;
    let finished = false;
    const finish = () => {
      if (finished) return;
      finished = true;
      window.clearTimeout(timer);
      resolve();
    };
    const timer = window.setTimeout(finish, 1800);
    const tick = () => {
      left -= 1;
      if (left <= 0) finish();
    };
    for (const it of items) {
      const img = new Image();
      img.onload = tick;
      img.onerror = tick;
      img.src = photoPreview(it.id);
    }
  });
}

/**
 * Viewer-driven photo wall. The WebSocket is open only while the wall is
 * actually visible and playing; closing it (pause, hidden tab, navigating away,
 * opening a preview) removes the last viewer, and the server stops its timer.
 * Every batch is preloaded from the SSD preview cache before it is shown, so
 * rotations are cross-faded instead of popping in image by image.
 */
export function useWallLive(enabled: boolean, count = 8, resetKey: string | number = '') {
  const [state, setState] = useState<WallState>({ items: [], interval: MIN_WALL_INTERVAL, status: 'idle' });
  const wsRef = useRef<WebSocket | null>(null);
  const applyRef = useRef<(p: WallPayload) => void>(() => undefined);
  const statusRef = useRef<WallStatus>('idle');
  const intervalRef = useRef(MIN_WALL_INTERVAL);
  const lastIDsRef = useRef<string[]>([]);
  const seqRef = useRef(0);
  statusRef.current = state.status;
  intervalRef.current = state.interval;

  const apply = useCallback((p: WallPayload) => {
    const items = Array.isArray(p.items) ? p.items : [];
    const nextInterval = p.interval && p.interval >= MIN_WALL_INTERVAL ? p.interval : intervalRef.current;
    // Preloading is asynchronous; if a newer batch arrives meanwhile, the older
    // one must not overwrite it when its images finish loading.
    const seq = ++seqRef.current;
    void preload(items).then(() => {
      if (seq !== seqRef.current) return;
      intervalRef.current = nextInterval;
      lastIDsRef.current = items.map((i) => i.id);
      setState((prev) => ({ items, interval: nextInterval, status: 'live' }));
    });
  }, []);
  applyRef.current = apply;

  useEffect(() => {
    if (!enabled) {
      setState((prev) => (prev.status === 'idle' ? prev : { ...prev, status: 'idle' }));
      return undefined;
    }
    let disposed = false;
    let retryTimer = 0;
    let fallbackStart = 0;
    let fallbackPoll = 0;
    let attempt = 0;

    const schedule = () => {
      if (disposed) return;
      attempt += 1;
      window.clearTimeout(retryTimer);
      retryTimer = window.setTimeout(connect, Math.min(1000 * attempt, 5000));
    };

    // Fallback for browsers or networks where the WebSocket cannot connect:
    // plain polling, paced by the same interval as the server-side rotation.
    const startFallback = () => {
      if (disposed || statusRef.current === 'live') return;
      const fetchBatch = async () => {
        try {
          const p = await api.wall(count, lastIDsRef.current);
          if (!disposed) applyRef.current(p);
        } catch {
          /* ignore, next poll retries */
        }
        if (disposed || statusRef.current === 'live') return;
        const wait = Math.max(MIN_WALL_INTERVAL, intervalRef.current) * 1000;
        fallbackPoll = window.setTimeout(fetchBatch, wait);
      };
      void fetchBatch();
    };

    const connect = () => {
      if (disposed) return;
      setState((prev) => (prev.status === 'live' ? prev : { ...prev, status: 'connecting' }));
      const proto = window.location.protocol === 'https:' ? 'wss' : 'ws';
      let ws: WebSocket;
      try {
        ws = new WebSocket(`${proto}://${window.location.host}/api/wall/live?count=${count}`);
      } catch {
        schedule();
        return;
      }
      wsRef.current = ws;
      ws.onopen = () => {
        attempt = 0;
      };
      ws.onmessage = (ev) => {
        if (disposed) return;
        try {
          const data = JSON.parse(String(ev.data)) as { type?: string } & WallPayload;
          if (data.type === 'wall' && Array.isArray(data.items)) {
            if (fallbackPoll) {
              window.clearTimeout(fallbackPoll);
              fallbackPoll = 0;
            }
            applyRef.current(data);
          }
        } catch {
          /* ignore malformed frame */
        }
      };
      ws.onerror = () => {
        try {
          ws.close();
        } catch {
          /* ignore */
        }
      };
      ws.onclose = () => {
        if (disposed) return;
        if (wsRef.current === ws) wsRef.current = null;
        schedule();
      };
    };

    fallbackStart = window.setTimeout(startFallback, 3500);
    connect();

    return () => {
      disposed = true;
      window.clearTimeout(retryTimer);
      window.clearTimeout(fallbackStart);
      window.clearTimeout(fallbackPoll);
      const ws = wsRef.current;
      wsRef.current = null;
      if (ws) {
        ws.onclose = null;
        ws.onerror = null;
        ws.onmessage = null;
        ws.onopen = null;
        try {
          ws.close();
        } catch {
          /* ignore */
        }
      }
    };
  }, [enabled, count, resetKey]);

  const requestNext = useCallback(() => {
    const ws = wsRef.current;
    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.send(JSON.stringify({ type: 'next' }));
      return;
    }
    api
      .wall(count, lastIDsRef.current)
      .then((p) => applyRef.current(p))
      .catch(() => undefined);
  }, [count]);

  return {
    items: state.items,
    interval: state.interval,
    status: state.status,
    requestNext,
  };
}
