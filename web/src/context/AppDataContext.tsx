import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from 'react';
import { api } from '../api';
import type { Overview, ScanJob } from '../types';
import { useToast } from './ToastContext';

interface AppDataContextValue {
  overview: Overview | null;
  loading: boolean;
  error: string | null;
  scan: ScanJob | null;
  scanning: boolean;
  generation: number;
  refresh: () => Promise<Overview | null>;
  startScan: (libraryId?: string) => Promise<boolean>;
  cancelScan: () => Promise<void>;
}

const AppDataContext = createContext<AppDataContextValue | null>(null);

export function errorMessage(err: unknown, fallback = '操作失败，请稍后再试'): string {
  if (err instanceof Error && err.message) return err.message;
  return fallback;
}

function scanSummary(job: ScanJob): string {
  const parts: string[] = [];
  if (job.added) parts.push(`新增 ${job.added}`);
  if (job.updated) parts.push(`更新 ${job.updated}`);
  if (job.skipped) parts.push(`跳过 ${job.skipped}`);
  if (job.removed) parts.push(`移除 ${job.removed}`);
  if (job.failed) parts.push(`失败 ${job.failed}`);
  return parts.join(' · ');
}

export function AppDataProvider({ children }: { children: ReactNode }) {
  const toast = useToast();
  const [overview, setOverview] = useState<Overview | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [scan, setScan] = useState<ScanJob | null>(null);
  const [generation, setGeneration] = useState(0);

  const refresh = useCallback(async (): Promise<Overview | null> => {
    try {
      const o = await api.overview();
      setOverview(o);
      setScan(o.scan ?? null);
      setError(null);
      return o;
    } catch (err) {
      setError(errorMessage(err, '无法加载照片库信息'));
      return null;
    }
  }, []);

  useEffect(() => {
    let alive = true;
    api
      .overview()
      .then((o) => {
        if (!alive) return;
        setOverview(o);
        setScan(o.scan ?? null);
        setError(null);
      })
      .catch((err) => {
        if (alive) setError(errorMessage(err, '无法加载照片库信息'));
      })
      .finally(() => {
        if (alive) setLoading(false);
      });
    return () => {
      alive = false;
    };
  }, []);

  // Poll only while a user-triggered scan is running. Nothing runs when idle.
  useEffect(() => {
    if (!scan?.running) return undefined;
    let stopped = false;
    const tick = async () => {
      try {
        const { scan: next } = await api.scanStatus();
        if (stopped || !next) return;
        setScan(next);
        if (!next.running) {
          const o = await api.overview();
          if (stopped) return;
          setOverview(o);
          setScan(o.scan ?? next);
          setGeneration((g) => g + 1);
          const summary = scanSummary(next);
          if (next.phase === 'canceled') {
            toast('已停止整理，已经整理好的照片会保留', 'default');
          } else if (next.phase === 'error') {
            toast(next.errors?.[0] || '整理没有完成，请稍后再试', 'error');
          } else if (next.total === 0 && next.errors && next.errors.length > 0) {
            toast(next.errors[0], 'error');
          } else if (summary) {
            toast(`整理完成 · ${summary}`, 'success');
          } else {
            toast('整理完成', 'success');
          }
        }
      } catch {
        // Transient polling failure: keep the last state and retry on next tick.
      }
    };
    const timer = window.setInterval(tick, 650);
    return () => {
      stopped = true;
      window.clearInterval(timer);
    };
  }, [scan?.running, scan?.id, toast]);

  const startScan = useCallback(
    async (libraryId?: string): Promise<boolean> => {
      try {
        const { scan: job } = await api.startScan(libraryId);
        setScan(job);
        return true;
      } catch (err) {
        toast(errorMessage(err), 'error');
        return false;
      }
    },
    [toast],
  );

  const cancelScan = useCallback(async () => {
    try {
      await api.cancelScan();
      toast('正在停止整理…', 'default');
    } catch (err) {
      toast(errorMessage(err), 'error');
    }
  }, [toast]);

  const value = useMemo<AppDataContextValue>(
    () => ({
      overview,
      loading,
      error,
      scan,
      scanning: Boolean(scan?.running),
      generation,
      refresh,
      startScan,
      cancelScan,
    }),
    [overview, loading, error, scan, generation, refresh, startScan, cancelScan],
  );

  return <AppDataContext.Provider value={value}>{children}</AppDataContext.Provider>;
}

export function useAppData(): AppDataContextValue {
  const ctx = useContext(AppDataContext);
  if (!ctx) throw new Error('useAppData must be used inside AppDataProvider');
  return ctx;
}
