"use client";

import { ProxyACLSquidCard } from "@/assets/components/ProxyACLSquidCard";
import { ProxyInspectRulesCard } from "@/assets/components/ProxyInspectRulesCard";
import { useInspectRulesEditor } from "@/assets/hooks/useInspectRulesEditor";
import { useRulesPageNavigationGuard } from "@/assets/hooks/useRulesPageNavigationGuard";
import { useTranslation } from "@/contexts/LocaleContext";
import type { RulesSectionUnsaved } from "@/types/rulesUnsaved";
import { Tabs } from "antd";
import { useCallback, useEffect, useState } from "react";
import { useManageInstanceId } from "@/assets/hooks/useManageInstanceId";

export default function InstanceRulesPage() {
  const { t } = useTranslation();
  const instanceId = useManageInstanceId();
  const [aclUnsaved, setAclUnsaved] = useState<RulesSectionUnsaved | null>(null);
  const [inspectUnsaved, setInspectUnsaved] = useState<RulesSectionUnsaved | null>(null);

  const inspectEditor = useInspectRulesEditor(instanceId ?? "");
  const {
    anyDirty: inspectAnyDirty,
    persist: inspectPersist,
    dirtyFor: inspectDirtyFor,
    discardFor: inspectDiscardFor,
  } = inspectEditor;

  const onAclUnsaved = useCallback((state: RulesSectionUnsaved) => {
    setAclUnsaved(state);
  }, []);

  useEffect(() => {
    if (!inspectAnyDirty) {
      setInspectUnsaved(null);
      return;
    }
    setInspectUnsaved({
      dirty: true,
      discard: () => {
        if (inspectDirtyFor("request")) inspectDiscardFor("request");
        if (inspectDirtyFor("response")) inspectDiscardFor("response");
      },
      save: inspectPersist,
    });
  }, [inspectAnyDirty, inspectDirtyFor, inspectDiscardFor, inspectPersist]);

  useRulesPageNavigationGuard(aclUnsaved, inspectUnsaved);

  if (!instanceId) {
    return null;
  }

  return (
    <Tabs
      defaultActiveKey="acl"
      items={[
        {
          key: "acl",
          label: t("rules.tabAcl"),
          children: (
            <div className="flex w-full flex-col gap-4 pt-2">
              <ProxyACLSquidCard instanceId={instanceId} onUnsavedChange={onAclUnsaved} />
            </div>
          ),
        },
        {
          key: "inspect-request",
          label: t("rules.tabInspectRequest"),
          children: (
            <div className="flex w-full flex-col gap-4 pt-2">
              <ProxyInspectRulesCard
                instanceId={instanceId}
                ruleType="request"
                editor={inspectEditor}
              />
            </div>
          ),
        },
        {
          key: "inspect-response",
          label: t("rules.tabInspectResponse"),
          children: (
            <div className="flex w-full flex-col gap-4 pt-2">
              <ProxyInspectRulesCard
                instanceId={instanceId}
                ruleType="response"
                editor={inspectEditor}
              />
            </div>
          ),
        },
      ]}
    />
  );
}