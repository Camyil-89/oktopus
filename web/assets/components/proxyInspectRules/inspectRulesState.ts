import type { ProxyInspectRuleDraft, ProxyInspectRuleType } from "@/types/inspect";
import { ensureRuleId } from "@/utils/uuidv7";

export type InspectRuleRow = ProxyInspectRuleDraft & { key: string };

export function rowsSnapshot(rows: InspectRuleRow[]) {
  const sorted = [...rows].sort((a, b) => a.sort_order - b.sort_order);
  return JSON.stringify(
    sorted.map(({ key: _k, ...r }) => ({
      id: r.id,
      name: r.name,
      script: r.script,
      rule_type: r.rule_type,
      action: r.action,
      enabled: r.enabled,
      mark_suspicious: r.mark_suspicious,
      sort_order: r.sort_order,
    })),
  );
}

export function rowsFromSnapshot(snapshot: string): InspectRuleRow[] {
  type SnapRow = Omit<InspectRuleRow, "key"> & { id: string };
  const items = JSON.parse(snapshot) as SnapRow[];
  return items.map((r) => ({
    ...r,
    rule_type: r.rule_type ?? "request",
    mark_suspicious: r.mark_suspicious ?? false,
    id: ensureRuleId(r.id),
    key: ensureRuleId(r.id),
  }));
}

export function filterRowsByType(rows: InspectRuleRow[], ruleType: ProxyInspectRuleType) {
  return rows
    .filter((r) => (r.rule_type ?? "request") === ruleType)
    .sort((a, b) => a.sort_order - b.sort_order)
    .map((r, i) => ({ ...r, sort_order: i }));
}

export function mergeTypedRows(
  requestRows: InspectRuleRow[],
  responseRows: InspectRuleRow[],
): ProxyInspectRuleDraft[] {
  const norm = (list: InspectRuleRow[], ruleType: ProxyInspectRuleType) =>
    list.map((r, i) => ({
      id: ensureRuleId(r.id),
      name: r.name,
      script: r.script,
      rule_type: ruleType,
      action: r.action,
      enabled: r.enabled,
      mark_suspicious: r.mark_suspicious ?? false,
      sort_order: i,
    }));
  return [...norm(requestRows, "request"), ...norm(responseRows, "response")];
}

export function combinedSnapshot(requestSnap: string, responseSnap: string) {
  return JSON.stringify({ request: requestSnap, response: responseSnap });
}

export function parseCombinedSnapshot(combined: string) {
  try {
    const parsed = JSON.parse(combined) as { request?: string; response?: string };
    if (parsed && typeof parsed === "object" && ("request" in parsed || "response" in parsed)) {
      return {
        request: parsed.request ?? rowsSnapshot([]),
        response: parsed.response ?? rowsSnapshot([]),
      };
    }
  } catch {
    // legacy: single list snapshot (request only)
  }
  return { request: combined, response: rowsSnapshot([]) };
}