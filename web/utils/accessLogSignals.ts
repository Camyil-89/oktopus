import type { ProxyAccessLogRow } from "@/types/accessLog";
import {
  normalizePolicyAnomalies,
  parseAccessLogExtra,
  type AccessLogExtra,
} from "@/utils/accessLogExtra";

export function accessLogDetectedAnomalyCount(
  extra: AccessLogExtra | unknown,
): number {
  const parsed = parseAccessLogExtra(extra);
  return normalizePolicyAnomalies(parsed.policy_anomaly, {
    detectedOnly: true,
  }).length;
}

export function accessLogRowDetectedAnomalyCount(
  row: ProxyAccessLogRow,
): number {
  return accessLogDetectedAnomalyCount(row.extra);
}

export type InspectSuspiciousExtra = {
  detect?: boolean;
  manual?: boolean;
  rule_id?: string;
  rule_name?: string;
};

export function accessLogInspectSuspiciousManual(
  extra: AccessLogExtra | unknown,
): boolean {
  const parsed = parseAccessLogExtra(extra);
  const block = parsed.inspect_suspicious as InspectSuspiciousExtra | undefined;
  return Boolean(block?.manual);
}

export function accessLogInspectSuspiciousActive(
  extra: AccessLogExtra | unknown,
): boolean {
  const parsed = parseAccessLogExtra(extra);
  const block = parsed.inspect_suspicious as InspectSuspiciousExtra | undefined;
  if (!block || typeof block !== "object") {
    return false;
  }
  return block.detect !== false;
}

export function accessLogRowSignalCount(row: ProxyAccessLogRow): number {
  let n = accessLogRowDetectedAnomalyCount(row);
  if (accessLogInspectSuspiciousActive(row.extra)) {
    n += 1;
  }
  return n;
}

export function accessLogRowHasDetectedSignals(
  row: ProxyAccessLogRow,
): boolean {
  return accessLogRowSignalCount(row) > 0;
}

export function accessLogRowIsUnviewedSignal(row: ProxyAccessLogRow): boolean {
  return accessLogRowHasDetectedSignals(row) && !row.viewed;
}