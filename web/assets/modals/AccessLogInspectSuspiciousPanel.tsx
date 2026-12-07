"use client";

import type { AccessLogExtra } from "@/utils/accessLogExtra";
import { useTranslation } from "@/contexts/LocaleContext";
import { Descriptions, Typography } from "antd";

type AccessLogInspectSuspiciousPanelProps = {
  inspectSuspicious: AccessLogExtra["inspect_suspicious"];
};

export function AccessLogInspectSuspiciousPanel({
  inspectSuspicious,
}: AccessLogInspectSuspiciousPanelProps) {
  const { t } = useTranslation();
  if (!inspectSuspicious || inspectSuspicious.detect === false) {
    return null;
  }
  const name = inspectSuspicious.rule_name?.trim();
  const ruleId = inspectSuspicious.rule_id?.trim();
  const manual = inspectSuspicious.manual === true;
  return (
    <div className="mb-4 overflow-hidden rounded-md border border-violet-500/35 bg-violet-500/10">
      <div className="border-b border-violet-500/25 px-4 py-3">
        <Typography.Text className="font-medium text-violet-100">
          {t("accessLog.inspectSuspicious.title")}
        </Typography.Text>
      </div>
      <div className="p-4">
        <Descriptions column={1} bordered size="small">
          {manual ? (
            <Descriptions.Item label={t("accessLog.inspectSuspicious.source")}>
              {t("accessLog.inspectSuspicious.manual")}
            </Descriptions.Item>
          ) : null}
          {name ? (
            <Descriptions.Item label={t("accessLog.inspectSuspicious.ruleName")}>
              {name}
            </Descriptions.Item>
          ) : null}
          {ruleId ? (
            <Descriptions.Item label={t("accessLog.inspectSuspicious.ruleId")}>
              <Typography.Text className="font-mono text-xs">{ruleId}</Typography.Text>
            </Descriptions.Item>
          ) : null}
        </Descriptions>
      </div>
    </div>
  );
}