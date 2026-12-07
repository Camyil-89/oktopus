"use client";

import type { AccessLogFiltersValues } from "@/assets/modals/AccessLogFiltersModal";
import { useProxyRuntimePollOptional } from "@/contexts/ProxyRuntimePollContext";
import { accessLogFiltersUseStatusProbe } from "@/utils/accessLogFilters";
import {
  countUnreadSignalsInRows,
  fetchAccessLogUnreadSignalRows,
} from "@/utils/accessLogUnreadProbe";
import { accessLogSuspiciousSignalsCount } from "@/utils/accessLogSuspiciousCounts";
import { subscribeAccessLogViewed } from "@/utils/accessLogViewed";
import { useEffect, useState } from "react";

/** Непросмотренные записи с detect=true в сегменте attacks (первая страница до 100). */
export function useAccessLogUnreadSignalsCount(
  filters: AccessLogFiltersValues,
  instanceId: string | undefined,
  refreshKey: number,
  pollIntervalMs = 0,
): number {
  const [count, setCount] = useState(0);
  const runtimePoll = useProxyRuntimePollOptional();
  const useStatusCounts =
    accessLogFiltersUseStatusProbe(filters) && runtimePoll != null;

  useEffect(() => {
    let cancelled = false;

    const applyCount = (n: number) => {
      if (!cancelled) {
        setCount(n);
      }
    };

    const load = async () => {
      if (useStatusCounts) {
        applyCount(
          accessLogSuspiciousSignalsCount(
            runtimePoll.accessLogSuspicious,
            instanceId,
          ),
        );
        return;
      }
      try {
        const rows = await fetchAccessLogUnreadSignalRows(filters, instanceId);
        applyCount(countUnreadSignalsInRows(rows));
      } catch {
        applyCount(0);
      }
    };

    void load();
    const unsub = subscribeAccessLogViewed(() => {
      void load();
    });
    const timer =
      !useStatusCounts && pollIntervalMs > 0
        ? setInterval(() => {
            void load();
          }, pollIntervalMs)
        : undefined;
    return () => {
      cancelled = true;
      unsub();
      if (timer) {
        clearInterval(timer);
      }
    };
  }, [
    filters,
    instanceId,
    refreshKey,
    pollIntervalMs,
    useStatusCounts,
    runtimePoll?.accessLogSuspicious,
    runtimePoll?.pollTick,
  ]);

  return count;
}