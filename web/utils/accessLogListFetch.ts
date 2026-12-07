import { listProxyAccessLog } from "@/api/proxy";
import type { AccessLogFiltersValues } from "@/assets/modals/AccessLogFiltersModal";
import type { ProxyAccessLogRow } from "@/types/accessLog";
import { buildAccessLogListParams } from "@/utils/accessLogListParams";
import { accessLogFiltersUseStatusProbe } from "@/utils/accessLogFilters";
import { normalizeAccessLogRow } from "@/utils/accessLogRow";
import { accessLogRowHasDetectedSignals } from "@/utils/accessLogSignals";
import type { AccessLogSegment } from "@/utils/accessLogSegment";

export type AccessLogListForUiResult = {
  results: ProxyAccessLogRow[];
  count: number;
};

export async function fetchAccessLogListForUi(
  page: number,
  pageSize: number,
  segment: AccessLogSegment,
  filters: AccessLogFiltersValues,
  instanceId?: string,
): Promise<AccessLogListForUiResult> {
  const res = await listProxyAccessLog(
    buildAccessLogListParams(page, pageSize, segment, filters, instanceId),
  );
  let results = res.results.map(normalizeAccessLogRow);
  if (segment === "attacks" && filters.unviewed_only) {
    results = results.filter((row) => accessLogRowHasDetectedSignals(row));
  }
  return {
    results,
    count: res.count,
  };
}

/** Бейдж вкладки attacks на странице журнала (без второго list). */
export function accessLogPageUnreadSignalsCount(
  filters: AccessLogFiltersValues,
  statusSignals: number,
): number {
  return accessLogFiltersUseStatusProbe(filters) ? statusSignals : 0;
}