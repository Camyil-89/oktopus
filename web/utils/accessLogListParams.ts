import type { AccessLogFiltersValues } from "@/assets/modals/AccessLogFiltersModal";
import { accessLogActionsToListParams } from "@/utils/accessLogFilters";
import type { AccessLogSegment } from "@/utils/accessLogSegment";

function nonEmptyList(values: string[]): string[] | undefined {
  const out = values.map((v) => v.trim()).filter(Boolean);
  return out.length > 0 ? out : undefined;
}

export function buildAccessLogListParams(
  page: number,
  pageSize: number,
  segment: AccessLogSegment,
  filters: AccessLogFiltersValues,
  instanceId?: string,
) {
  const attackParams =
    segment === "attacks"
      ? {
          attack_kinds: nonEmptyList(filters.attack_kinds),
          policy_anomaly_q: filters.policy_anomaly_q || undefined,
        }
      : {};
  const scopedInstance = instanceId?.trim();
  const instanceIds = scopedInstance
    ? [scopedInstance]
    : nonEmptyList(filters.instance_ids);
  return {
    page,
    page_size: pageSize,
    segment,
    unviewed_only:
      segment === "attacks" && filters.unviewed_only ? true : undefined,
    id: filters.id || undefined,
    user: filters.user || undefined,
    source: filters.source || undefined,
    destination: filters.destination || undefined,
    url: filters.url || undefined,
    search_only: filters.search_only || undefined,
    from: filters.from || undefined,
    to: filters.to || undefined,
    ...accessLogActionsToListParams(filters.actions),
    ...attackParams,
    decision_rule_ref: filters.decision_rule_ref || undefined,
    inspect_rule_ids: nonEmptyList(filters.inspect_rule_ids),
    instance_ids: instanceIds,
  };
}