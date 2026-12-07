import { listProxyAccessLog } from "@/api/proxy";
import type { AccessLogFiltersValues } from "@/assets/modals/AccessLogFiltersModal";
import type { ProxyAccessLogRow } from "@/types/accessLog";
import { buildAccessLogListParams } from "@/utils/accessLogListParams";
import { normalizeAccessLogRow } from "@/utils/accessLogRow";
import { accessLogRowIsUnviewedSignal } from "@/utils/accessLogSignals";

export const ACCESS_LOG_UNREAD_PROBE_PAGE_SIZE = 100;

export function countUnreadSignalsInRows(rows: ProxyAccessLogRow[]): number {
  let n = 0;
  for (const row of rows) {
    if (accessLogRowIsUnviewedSignal(row)) {
      n += 1;
    }
  }
  return n;
}

export function unreadSignalRowIds(rows: ProxyAccessLogRow[]): string[] {
  const out: string[] = [];
  for (const row of rows) {
    if (accessLogRowIsUnviewedSignal(row)) {
      out.push(row.id);
    }
  }
  return out;
}

export async function fetchAccessLogUnreadSignalRows(
  filters: AccessLogFiltersValues,
  instanceId?: string,
): Promise<ProxyAccessLogRow[]> {
  const list = await listProxyAccessLog(
    buildAccessLogListParams(
      1,
      ACCESS_LOG_UNREAD_PROBE_PAGE_SIZE,
      "attacks",
      filters,
      instanceId,
    ),
  );
  return list.results.map(normalizeAccessLogRow);
}

export async function fetchAccessLogUnreadSignalsCount(
  filters: AccessLogFiltersValues,
  instanceId?: string,
): Promise<number> {
  const rows = await fetchAccessLogUnreadSignalRows(filters, instanceId);
  return countUnreadSignalsInRows(rows);
}

export async function fetchAccessLogUnreadSignalIds(
  filters: AccessLogFiltersValues,
  instanceId?: string,
): Promise<string[]> {
  const rows = await fetchAccessLogUnreadSignalRows(filters, instanceId);
  return unreadSignalRowIds(rows);
}