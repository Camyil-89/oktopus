"use client";

import * as proxyApi from "@/api/proxy";
import {
  combinedSnapshot,
  filterRowsByType,
  mergeTypedRows,
  parseCombinedSnapshot,
  rowsFromSnapshot,
  rowsSnapshot,
  type InspectRuleRow,
} from "@/assets/components/proxyInspectRules/inspectRulesState";
import type { ProxyInspectCompileStatus, ProxyInspectRuleType } from "@/types/inspect";
import { App } from "antd";
import { useApiErrorMessage, useTranslation } from "@/contexts/LocaleContext";
import { useCallback, useEffect, useMemo, useState } from "react";

export function useInspectRulesEditor(instanceId: string) {
  const { message } = App.useApp();
  const { t } = useTranslation();
  const formatApiError = useApiErrorMessage();
  const [status, setStatus] = useState<ProxyInspectCompileStatus | null>(null);
  const [requestRows, setRequestRows] = useState<InspectRuleRow[]>([]);
  const [responseRows, setResponseRows] = useState<InspectRuleRow[]>([]);
  const [savedSnapshot, setSavedSnapshot] = useState(() =>
    combinedSnapshot(rowsSnapshot([]), rowsSnapshot([])),
  );
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [connectMode, setConnectMode] = useState<"mitm" | "tunnel" | null>(null);
  const mitmRequired = connectMode !== null && connectMode !== "mitm";

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const [st, list, settings] = await Promise.all([
        proxyApi.getProxyInspectStatus(instanceId),
        proxyApi.listProxyInspectRules(instanceId),
        proxyApi.getProxyInstance(instanceId),
      ]);
      setConnectMode(settings.connect_mode);
      setStatus(st);
      const all: InspectRuleRow[] = list.map((r) => ({
        key: r.id,
        id: r.id,
        name: r.name,
        script: r.script,
        rule_type: r.rule_type ?? "request",
        action: r.action,
        enabled: r.enabled,
        mark_suspicious: r.mark_suspicious ?? false,
        sort_order: r.sort_order,
      }));
      const req = filterRowsByType(all, "request");
      const resp = filterRowsByType(all, "response");
      setRequestRows(req);
      setResponseRows(resp);
      setSavedSnapshot(combinedSnapshot(rowsSnapshot(req), rowsSnapshot(resp)));
    } catch (e) {
      message.error(formatApiError(e, t("inspect.loadFailed")));
    } finally {
      setLoading(false);
    }
  }, [formatApiError, instanceId, message, t]);

  useEffect(() => {
    void load();
  }, [load]);

  useEffect(() => {
    if (!status || status.build_status !== "building") return;
    const handle = window.setInterval(() => void load(), 2000);
    return () => window.clearInterval(handle);
  }, [status, load]);

  const dirtyFor = useCallback(
    (ruleType: ProxyInspectRuleType) => {
      const { request, response } = parseCombinedSnapshot(savedSnapshot);
      const current =
        ruleType === "request" ? rowsSnapshot(requestRows) : rowsSnapshot(responseRows);
      const saved = ruleType === "request" ? request : response;
      return current !== saved;
    },
    [requestRows, responseRows, savedSnapshot],
  );

  const anyDirty = useMemo(() => {
    const current = combinedSnapshot(
      rowsSnapshot(requestRows),
      rowsSnapshot(responseRows),
    );
    return current !== savedSnapshot;
  }, [requestRows, responseRows, savedSnapshot]);

  const persist = useCallback(async (): Promise<boolean> => {
    setSaving(true);
    try {
      const payload = mergeTypedRows(requestRows, responseRows);
      await proxyApi.syncProxyInspectRules(instanceId, payload);
      message.success(t("inspect.saved"));
      await load();
      return true;
    } catch (e) {
      message.error(formatApiError(e, t("inspect.saveFailed")));
      return false;
    } finally {
      setSaving(false);
    }
  }, [formatApiError, instanceId, load, message, requestRows, responseRows, t]);

  const discardFor = useCallback(
    (ruleType: ProxyInspectRuleType) => {
      const { request, response } = parseCombinedSnapshot(savedSnapshot);
      if (ruleType === "request") {
        setRequestRows(rowsFromSnapshot(request));
      } else {
        setResponseRows(rowsFromSnapshot(response));
      }
    },
    [savedSnapshot],
  );

  return {
    requestRows,
    setRequestRows,
    responseRows,
    setResponseRows,
    loading,
    saving,
    status,
    mitmRequired,
    load,
    persist,
    dirtyFor,
    anyDirty,
    discardFor,
  };
}

export type InspectRulesEditor = ReturnType<typeof useInspectRulesEditor>;