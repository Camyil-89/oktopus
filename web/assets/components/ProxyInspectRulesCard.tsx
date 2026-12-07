"use client";

import { buildInspectAgentPrompt } from "@/assets/inspect/inspectAgentPrompt";
import {
  INSPECT_LUA_API_REFERENCE,
  INSPECT_LUA_BUILTIN_EXAMPLES,
  INSPECT_LUA_EXAMPLES,
  INSPECT_LUA_RESPONSE_API_REFERENCE,
  INSPECT_LUA_RESPONSE_BUILTIN_EXAMPLES,
  INSPECT_LUA_RESPONSE_EXAMPLES,
} from "@/assets/inspect/luaExamples";
import { INSPECT_LUA_CUSTOM_EXAMPLES } from "@/assets/inspect/luaExamples.custom";
import type { InspectRulesEditor } from "@/assets/hooks/useInspectRulesEditor";
import { ProxyInspectRulesTabPanel } from "@/assets/components/proxyInspectRules/ProxyInspectRulesTabPanel";
import { downloadTextFile } from "@/utils/downloadText";
import type { ProxyInspectCompileStatus, ProxyInspectRuleType } from "@/types/inspect";
import { CopyOutlined, DownloadOutlined } from "@ant-design/icons";
import { App, Alert, Button, Card, Space, Tag, Typography } from "antd";
import { useTranslation } from "@/contexts/LocaleContext";
import type { TranslateFn } from "@/i18n/translate";
import { useMemo } from "react";

function buildStatusTag(st: ProxyInspectCompileStatus, t: TranslateFn) {
  switch (st.build_status) {
    case "building":
      return <Tag color="processing">{t("inspect.compiling")}</Tag>;
    case "error":
      return <Tag color="error">{t("inspect.error")}</Tag>;
    case "ready":
      return <Tag color="success">{t("inspect.ready")}</Tag>;
    default:
      return <Tag>{t("inspect.pending")}</Tag>;
  }
}

type ProxyInspectRulesCardProps = {
  instanceId: string;
  ruleType: ProxyInspectRuleType;
  editor: InspectRulesEditor;
};

export function ProxyInspectRulesCard({
  instanceId,
  ruleType,
  editor,
}: ProxyInspectRulesCardProps) {
  const { message } = App.useApp();
  const { t } = useTranslation();

  const rows = ruleType === "request" ? editor.requestRows : editor.responseRows;
  const setRows =
    ruleType === "request" ? editor.setRequestRows : editor.setResponseRows;
  const dirty = editor.dirtyFor(ruleType);
  const cardTitle =
    ruleType === "request" ? t("inspect.cardTitleRequest") : t("inspect.cardTitleResponse");

  const agentPromptText = useMemo(() => buildInspectAgentPrompt(), []);

  const copyAgentPrompt = async () => {
    try {
      await navigator.clipboard.writeText(agentPromptText);
      message.success(t("inspect.promptCopied"));
    } catch {
      message.error(t("common.copyFailed"));
    }
  };

  const downloadAgentPrompt = () => {
    const stamp = new Date().toISOString().replace(/[:.]/g, "-").slice(0, 19);
    downloadTextFile(agentPromptText, `oktopus-inspect-agent-prompt-${stamp}.txt`);
  };

  const defaultRequestScript =
    INSPECT_LUA_EXAMPLES[0]?.script ?? INSPECT_LUA_BUILTIN_EXAMPLES[0]?.script ?? "";
  const defaultResponseScript =
    INSPECT_LUA_RESPONSE_EXAMPLES[0]?.script ??
    INSPECT_LUA_RESPONSE_BUILTIN_EXAMPLES[0]?.script ??
    "";

  const panelProps =
    ruleType === "request"
      ? {
          defaultExampleScript: defaultRequestScript,
          apiReference: INSPECT_LUA_API_REFERENCE,
          examples: [...INSPECT_LUA_CUSTOM_EXAMPLES, ...INSPECT_LUA_BUILTIN_EXAMPLES],
        }
      : {
          defaultExampleScript: defaultResponseScript,
          apiReference: INSPECT_LUA_RESPONSE_API_REFERENCE,
          examples: INSPECT_LUA_RESPONSE_BUILTIN_EXAMPLES,
        };

  return (
    <div className="relative flex flex-col gap-4">
      {editor.mitmRequired ? (
        <Alert
          type="warning"
          showIcon
          message={t("inspect.mitmOnlyTitle")}
          description={t("inspect.mitmOnlyDesc")}
        />
      ) : null}
      <div
        className={
          editor.mitmRequired
            ? "pointer-events-none flex flex-col gap-4 opacity-45 select-none"
            : "flex flex-col gap-4"
        }
      >
        <Card
          title={cardTitle}
          extra={
            <Space wrap>
              {editor.status ? buildStatusTag(editor.status, t) : null}
              {dirty ? <Tag color="warning">{t("inspect.draft")}</Tag> : null}
              <Button icon={<CopyOutlined />} onClick={() => void copyAgentPrompt()}>
                {t("inspect.aiPrompt")}
              </Button>
              <Button icon={<DownloadOutlined />} onClick={downloadAgentPrompt}>
                {t("inspect.downloadTxt")}
              </Button>
              <Button
                type="primary"
                loading={editor.saving}
                disabled={editor.loading || !editor.anyDirty}
                onClick={() => void editor.persist()}
              >
                {t("inspect.saveApply")}
              </Button>
            </Space>
          }
        >
          {editor.status?.build_error ? (
            <Typography.Text type="danger" className="mb-3 block">
              {editor.status.build_error}
            </Typography.Text>
          ) : null}
          <ProxyInspectRulesTabPanel
            instanceId={instanceId}
            ruleType={ruleType}
            rows={rows}
            onRowsChange={setRows}
            loading={editor.loading}
            {...panelProps}
          />
        </Card>
      </div>
    </div>
  );
}