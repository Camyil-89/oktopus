"use client";

import * as proxyApi from "@/api/proxy";
import type {
  ProxyAccessLogSuspiciousCounts,
  ProxyInstanceRuntimeStatus,
  ProxyRuntimeStatus,
} from "@/types/proxy";
import { runtimeStatusFingerprint } from "@/utils/runtimeStatusFingerprint";
import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from "react";

const POLL_MS = 3000;

type ProxyRuntimePollContextValue = {
  status: ProxyRuntimeStatus | null;
  statusError: unknown | null;
  runtimeById: Record<string, ProxyInstanceRuntimeStatus>;
  accessLogSuspicious: ProxyAccessLogSuspiciousCounts | null;
  /** Меняется при каждом успешном poll (в т.ч. обновление probe). */
  pollTick: number;
  /** Немедленный опрос runtime (вне интервала). */
  pollNow: () => Promise<void>;
};

const ProxyRuntimePollContext = createContext<ProxyRuntimePollContextValue | null>(
  null,
);

export function ProxyRuntimePollProvider({ children }: { children: ReactNode }) {
  const [status, setStatus] = useState<ProxyRuntimeStatus | null>(null);
  const [statusError, setStatusError] = useState<unknown | null>(null);
  const [runtimeById, setRuntimeById] = useState<
    Record<string, ProxyInstanceRuntimeStatus>
  >({});
  const [accessLogSuspicious, setAccessLogSuspicious] =
    useState<ProxyAccessLogSuspiciousCounts | null>(null);
  const [pollTick, setPollTick] = useState(0);
  const runtimeFpRef = useRef("");

  const applyStatus = useCallback((st: ProxyRuntimeStatus) => {
    const fp = runtimeStatusFingerprint(st);
    if (fp !== runtimeFpRef.current) {
      runtimeFpRef.current = fp;
      setStatus(st);
      const next: Record<string, ProxyInstanceRuntimeStatus> = {};
      for (const row of st.instances ?? []) {
        next[row.id] = row;
      }
      setRuntimeById(next);
    }
    setAccessLogSuspicious(st.access_log_suspicious ?? null);
    setPollTick((n) => n + 1);
  }, []);

  const pollNow = useCallback(async () => {
    try {
      const st = await proxyApi.getProxyRuntimeStatus();
      setStatusError(null);
      applyStatus(st);
    } catch (e) {
      setStatusError(e);
    }
  }, [applyStatus]);

  useEffect(() => {
    let cancelled = false;

    const poll = async () => {
      try {
        const st = await proxyApi.getProxyRuntimeStatus();
        if (!cancelled) {
          setStatusError(null);
          applyStatus(st);
        }
      } catch (e) {
        if (!cancelled) {
          setStatusError(e);
        }
      }
    };

    void poll();
    const timer = setInterval(() => {
      void poll();
    }, POLL_MS);
    return () => {
      cancelled = true;
      clearInterval(timer);
    };
  }, [applyStatus]);

  const value = useMemo(
    () => ({
      status,
      statusError,
      runtimeById,
      accessLogSuspicious,
      pollTick,
      pollNow,
    }),
    [status, statusError, runtimeById, accessLogSuspicious, pollTick, pollNow],
  );

  return (
    <ProxyRuntimePollContext.Provider value={value}>
      {children}
    </ProxyRuntimePollContext.Provider>
  );
}

export function useProxyRuntimePoll(): ProxyRuntimePollContextValue {
  const ctx = useContext(ProxyRuntimePollContext);
  if (!ctx) {
    throw new Error("useProxyRuntimePoll requires ProxyRuntimePollProvider");
  }
  return ctx;
}

/** Для компонентов вне провайдера — без исключения. */
export function useProxyRuntimePollOptional(): ProxyRuntimePollContextValue | null {
  return useContext(ProxyRuntimePollContext);
}