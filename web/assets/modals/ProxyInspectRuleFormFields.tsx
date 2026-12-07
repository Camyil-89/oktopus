"use client";

import { InspectLuaTemplatePicker } from "@/assets/inspect/InspectLuaTemplatePicker";
import {
  INSPECT_LUA_EXAMPLES,
  INSPECT_LUA_RESPONSE_EXAMPLES,
} from "@/assets/inspect/luaExamples";
import type { ProxyInspectRuleType } from "@/types/inspect";
import { MODAL_TEMPLATE_FIELD_HEIGHT_CSS } from "@/assets/modals/modalConfig";
import { useTranslation } from "@/contexts/LocaleContext";
import type { ProxyInspectRuleDraft } from "@/types/inspect";
import { Form, Input, Select, Switch, Tabs } from "antd";
import type { FormInstance } from "antd";

export type ProxyInspectRuleFormValues = ProxyInspectRuleDraft;

type ProxyInspectRuleFormFieldsProps = {
  form: FormInstance<ProxyInspectRuleFormValues>;
  readOnly?: boolean;
  ruleType?: ProxyInspectRuleType;
};

export function proxyInspectRuleToFormValues(
  rule: Pick<
    ProxyInspectRuleDraft,
    "name" | "script" | "action" | "enabled" | "mark_suspicious" | "sort_order"
  >,
): ProxyInspectRuleFormValues {
  return {
    name: rule.name,
    script: rule.script,
    action: rule.action,
    enabled: rule.enabled,
    mark_suspicious: rule.mark_suspicious ?? false,
    sort_order: rule.sort_order,
  };
}

export function ProxyInspectRuleFormFields({
  form,
  readOnly = false,
  ruleType = "request",
}: ProxyInspectRuleFormFieldsProps) {
  const { t } = useTranslation();
  const isResponse = ruleType === "response";
  const denyLabel = isResponse ? t("inspect.denyResponse") : t("inspect.denyRequest");
  const allowLabel = isResponse ? t("inspect.allowResponse") : t("inspect.allowRequest");
  const templateExamples =
    ruleType === "response" ? INSPECT_LUA_RESPONSE_EXAMPLES : INSPECT_LUA_EXAMPLES;
  return (
    <Form form={form} layout="vertical" className="flex flex-col gap-0">
      <Form.Item name="rule_type" hidden>
        <Input />
      </Form.Item>
      <Tabs
        items={[
          {
            key: "settings",
            label: t("inspect.formSettings"),
            children: (
              <div className="flex flex-col gap-0 pt-2">
                <Form.Item
                  name="name"
                  preserve
                  label={t("inspect.formName")}
                  rules={readOnly ? undefined : [{ required: true }]}
                >
                  <Input readOnly={readOnly} />
                </Form.Item>
                <Form.Item
                  name="action"
                  label={t("inspect.formOnMatch")}
                  rules={readOnly ? undefined : [{ required: true }]}
                >
                  <Select
                    disabled={readOnly}
                    options={[
                      { value: 0, label: denyLabel },
                      { value: 1, label: allowLabel },
                    ]}
                  />
                </Form.Item>
                <Form.Item name="enabled" label={t("inspect.formEnabled")} valuePropName="checked">
                  <Switch disabled={readOnly} />
                </Form.Item>
                <Form.Item
                  name="mark_suspicious"
                  label={t("inspect.formMarkSuspicious")}
                  valuePropName="checked"
                  extra={t("inspect.formMarkSuspiciousHint")}
                >
                  <Switch disabled={readOnly} />
                </Form.Item>
              </div>
            ),
          },
          {
            key: "template",
            label: t("inspect.formTemplate"),
            forceRender: true,
            children: (
              <div className="flex flex-col gap-0 pt-2">
                <InspectLuaTemplatePicker
                  examples={templateExamples}
                  form={form}
                  disabled={readOnly}
                />
                <Form.Item
                  className="mb-0"
                  name="script"
                  label="Lua: function inspect(ctx)"
                  rules={readOnly ? undefined : [{ required: true }]}
                >
                  <Input.TextArea
                    className="font-mono text-xs"
                    spellCheck={false}
                    readOnly={readOnly}
                    style={{
                      height: MODAL_TEMPLATE_FIELD_HEIGHT_CSS,
                      resize: "none",
                    }}
                  />
                </Form.Item>
              </div>
            ),
          },
        ]}
      />
    </Form>
  );
}
