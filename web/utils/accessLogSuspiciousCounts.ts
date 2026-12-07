import type { ProxyAccessLogSuspiciousCounts } from "@/types/proxy";

/** Число активных признаков из status (первая страница probe, до 100). */
export function accessLogSuspiciousSignalsCount(
  counts: ProxyAccessLogSuspiciousCounts | null | undefined,
  instanceId?: string,
): number {
  if (!counts) {
    return 0;
  }
  const scoped = instanceId?.trim();
  if (scoped) {
    return counts.instances[scoped] ?? 0;
  }
  return counts.signals;
}