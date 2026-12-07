import {
  ACCESS_LOG_EMPTY_FILTERS,
  type AccessLogFiltersValues,
} from "@/assets/modals/AccessLogFiltersModal";
import type { ListProxyAccessLogParams } from "@/types/accessLog";
import type { AccessLogSegment } from "@/utils/accessLogSegment";

/** Значение фильтра «Действие» (без errors — см. вкладку). */
export type AccessLogActionFilter = "0" | "1";

export function parseAccessLogActionFilter(
  raw: unknown,
): AccessLogActionFilter | "" {
  if (raw === "0" || raw === "1") {
    return raw;
  }
  return "";
}

export function parseAccessLogActionFilters(raw: unknown): AccessLogActionFilter[] {
  if (Array.isArray(raw)) {
    return raw.filter((v): v is AccessLogActionFilter => v === "0" || v === "1");
  }
  const one = parseAccessLogActionFilter(raw);
  return one ? [one] : [];
}

export function parseAccessLogStringList(raw: unknown): string[] {
  if (Array.isArray(raw)) {
    return raw.filter((v): v is string => typeof v === "string" && v.trim() !== "");
  }
  if (typeof raw === "string" && raw.trim() !== "") {
    return [raw.trim()];
  }
  return [];
}

/** Старые сохранённые фильтры: error_kind / action=errors → вкладка errors. */
export function migrateAccessLogSegmentFromStorage(
  parsed: Record<string, unknown>,
): AccessLogSegment | null {
  const seg = parsed.segment;
  if (seg === "traffic" || seg === "attacks" || seg === "errors") {
    return seg;
  }
  const action = parsed.action;
  const ek = parsed.error_kind;
  if (
    action === "errors" ||
    ek === "any" ||
    ek === "auth" ||
    ek === "inspect" ||
    ek === "gateway"
  ) {
    return "errors";
  }
  return null;
}

export function accessLogActionsToListParams(
  actions: AccessLogActionFilter[],
): Pick<ListProxyAccessLogParams, "actions"> {
  const unique = [...new Set(actions)];
  if (unique.length === 1) {
    return { actions: unique };
  }
  return {};
}

export function accessLogStringListActive(values: string[]): boolean {
  return values.some((v) => v.trim() !== "");
}

export function parseStoredAccessLogFilters(
  parsed: Record<string, unknown>,
): AccessLogFiltersValues {
  const rawAction = parsed.action;
  let actions = parseAccessLogActionFilters(rawAction);
  if (rawAction === "errors") {
    actions = [];
  }
  const p = parsed as Partial<AccessLogFiltersValues> & {
    instance_id?: string;
    attack_kind?: string;
    inspect_rule_id?: string;
    action?: unknown;
  };
  return {
    ...ACCESS_LOG_EMPTY_FILTERS,
    instance_ids: parseAccessLogStringList(p.instance_ids ?? p.instance_id),
    id: typeof p.id === "string" ? p.id : "",
    user: typeof p.user === "string" ? p.user : "",
    source: typeof p.source === "string" ? p.source : "",
    destination: typeof p.destination === "string" ? p.destination : "",
    url: typeof p.url === "string" ? p.url : "",
    search_only: Boolean(p.search_only),
    from: typeof p.from === "string" ? p.from : "",
    to: typeof p.to === "string" ? p.to : "",
    actions,
    attack_kinds: parseAccessLogStringList(p.attack_kinds ?? p.attack_kind),
    policy_anomaly_q:
      typeof p.policy_anomaly_q === "string" ? p.policy_anomaly_q : "",
    decision_rule_ref:
      typeof p.decision_rule_ref === "string" ? p.decision_rule_ref : "",
    inspect_rule_ids: parseAccessLogStringList(
      p.inspect_rule_ids ?? p.inspect_rule_id,
    ),
    unviewed_only: Boolean(p.unviewed_only),
  };
}

/** Счётчики segment=attacks из GET /api/proxy/status (без отдельного list). */
export function accessLogFiltersUseStatusProbe(
  filters: AccessLogFiltersValues,
): boolean {
  return !accessLogFiltersActive(filters);
}

export function accessLogFiltersActive(filters: AccessLogFiltersValues): boolean {
  return (
    filters.id !== "" ||
    filters.user !== "" ||
    filters.source !== "" ||
    filters.destination !== "" ||
    filters.url !== "" ||
    filters.search_only ||
    filters.from !== "" ||
    filters.to !== "" ||
    accessLogStringListActive(filters.actions) ||
    accessLogStringListActive(filters.attack_kinds) ||
    filters.policy_anomaly_q !== "" ||
    filters.decision_rule_ref !== "" ||
    accessLogStringListActive(filters.inspect_rule_ids) ||
    accessLogStringListActive(filters.instance_ids) ||
    filters.unviewed_only
  );
}