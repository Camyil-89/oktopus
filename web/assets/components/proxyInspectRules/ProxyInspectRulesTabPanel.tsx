"use client";

import * as proxyApi from "@/api/proxy";
import type { InspectLuaExample } from "@/assets/inspect/inspectLuaExample";
import { ProxyInspectRuleFormFields } from "@/assets/modals/ProxyInspectRuleFormFields";
import { scrollableModalProps } from "@/assets/modals/modalConfig";
import { PanelTable } from "@/assets/components/PanelTable";
import type { ProxyInspectRuleDraft, ProxyInspectRuleType } from "@/types/inspect";
import {
  ArrowDownOutlined,
  ArrowUpOutlined,
  DeleteOutlined,
  EditOutlined,
  PlusOutlined,
} from "@ant-design/icons";
import { App, Button, Collapse, Form, Modal, Space, Switch, Table, Tag, Typography } from "antd";
import type { ColumnsType } from "antd/es/table";
import { useApiErrorMessage, useTranslation } from "@/contexts/LocaleContext";
import { useState } from "react";
import { ensureRuleId } from "@/utils/uuidv7";
import type { InspectRuleRow } from "./inspectRulesState";

type Props = {
  instanceId: string;
  ruleType: ProxyInspectRuleType;
  rows: InspectRuleRow[];
  onRowsChange: (rows: InspectRuleRow[]) => void;
  loading: boolean;
  defaultExampleScript: string;
  apiReference: string;
  examples: InspectLuaExample[];
};

export function ProxyInspectRulesTabPanel({
  instanceId,
  ruleType,
  rows,
  onRowsChange,
  loading,
  defaultExampleScript,
  apiReference,
  examples,
}: Props) {
  const { message } = App.useApp();
  const { t } = useTranslation();
  const formatApiError = useApiErrorMessage();
  const [modalOpen, setModalOpen] = useState(false);
  const [editKey, setEditKey] = useState<string | null>(null);
  const [scriptValidateLoading, setScriptValidateLoading] = useState(false);
  const [form] = Form.useForm<ProxyInspectRuleDraft>();

  const openCreate = () => {
    setEditKey(null);
    form.setFieldsValue({
      name: "",
      script: defaultExampleScript,
      action: 0,
      enabled: true,
      mark_suspicious: false,
      rule_type: ruleType,
    });
    setModalOpen(true);
  };

  const openEdit = (row: InspectRuleRow) => {
    setEditKey(row.key);
    form.setFieldsValue({
      name: row.name,
      script: row.script,
      action: row.action,
      enabled: row.enabled,
      mark_suspicious: row.mark_suspicious ?? false,
      rule_type: ruleType,
    });
    setModalOpen(true);
  };

  const validateModalScript = async (): Promise<boolean> => {
    let script: string;
    try {
      ({ script } = await form.validateFields(["script"]));
    } catch {
      return false;
    }
    setScriptValidateLoading(true);
    try {
      await proxyApi.validateProxyInspectScript(instanceId, { script });
      message.success(t("inspect.scriptOk"));
      return true;
    } catch (e) {
      message.error(formatApiError(e, t("inspect.scriptValidateFailed")));
      return false;
    } finally {
      setScriptValidateLoading(false);
    }
  };

  const saveModal = async () => {
    let values: ProxyInspectRuleDraft;
    try {
      values = await form.validateFields();
    } catch {
      return;
    }
    setScriptValidateLoading(true);
    try {
      await proxyApi.validateProxyInspectScript(instanceId, { script: values.script });
    } catch (e) {
      message.error(formatApiError(e, t("inspect.fixLua")));
      return;
    } finally {
      setScriptValidateLoading(false);
    }
    if (editKey) {
      onRowsChange(
        rows.map((r) =>
          r.key === editKey
            ? {
                ...r,
                id: ensureRuleId(r.id),
                name: values.name,
                script: values.script,
                action: values.action,
                enabled: values.enabled,
                mark_suspicious: values.mark_suspicious ?? false,
                rule_type: ruleType,
              }
            : r,
        ),
      );
    } else {
      const newId = ensureRuleId(undefined);
      onRowsChange([
        ...rows,
        {
          key: newId,
          id: newId,
          name: values.name,
          script: values.script,
          action: values.action,
          enabled: values.enabled,
          mark_suspicious: values.mark_suspicious ?? false,
          rule_type: ruleType,
          sort_order: rows.length,
        },
      ]);
    }
    setModalOpen(false);
  };

  const move = (index: number, dir: -1 | 1) => {
    const j = index + dir;
    if (j < 0 || j >= rows.length) return;
    const copy = [...rows];
    [copy[index], copy[j]] = [copy[j], copy[index]];
    onRowsChange(copy.map((r, i) => ({ ...r, sort_order: i })));
  };

  const remove = (key: string) => {
    onRowsChange(
      rows.filter((r) => r.key !== key).map((r, i) => ({ ...r, sort_order: i })),
    );
  };

  const toggleEnabled = (key: string, enabled: boolean) => {
    onRowsChange(rows.map((r) => (r.key === key ? { ...r, enabled } : r)));
  };

  const insertExampleAsNewRule = (ex: InspectLuaExample) => {
    setEditKey(null);
    form.setFieldsValue({
      name: ex.title,
      script: ex.script,
      action: 0,
      enabled: true,
      mark_suspicious: false,
      rule_type: ruleType,
    });
    setModalOpen(true);
  };

  const columns: ColumnsType<InspectRuleRow> = [
    { title: "№", width: 48, render: (_, __, i) => i + 1 },
    { title: t("common.name"), dataIndex: "name" },
    {
      title: t("inspect.onMatch"),
      dataIndex: "action",
      width: 160,
      render: (a: 0 | 1) =>
        a === 0 ? (
          <Tag color="error">{t("inspect.deny")}</Tag>
        ) : (
          <Tag color="success">{t("inspect.allow")}</Tag>
        ),
    },
    {
      title: t("inspect.enabledCol"),
      width: 56,
      align: "center",
      render: (_, r) => (
        <Switch
          size="small"
          checked={r.enabled}
          onChange={(checked) => toggleEnabled(r.key, checked)}
        />
      ),
    },
    {
      title: "",
      width: 200,
      render: (_, row, index) => (
        <Space size="small">
          <Button
            type="text"
            size="small"
            icon={<ArrowUpOutlined />}
            disabled={index === 0}
            onClick={() => move(index, -1)}
          />
          <Button
            type="text"
            size="small"
            icon={<ArrowDownOutlined />}
            disabled={index === rows.length - 1}
            onClick={() => move(index, 1)}
          />
          <Button type="text" size="small" icon={<EditOutlined />} onClick={() => openEdit(row)} />
          <Button
            type="text"
            size="small"
            danger
            icon={<DeleteOutlined />}
            onClick={() => remove(row.key)}
          />
        </Space>
      ),
    },
  ];

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-row justify-end">
        <Button icon={<PlusOutlined />} onClick={openCreate}>
          {t("inspect.rule")}
        </Button>
      </div>
      <PanelTable>
        <Table<InspectRuleRow>
          size="small"
          rowKey="key"
          loading={loading}
          pagination={false}
          tableLayout="fixed"
          scroll={{ x: 720 }}
          columns={columns}
          dataSource={rows}
          rowClassName={(r) =>
            r.enabled
              ? "row-hover"
              : "row-hover [&>td]:opacity-50 [&>td:nth-child(4)]:opacity-100 [&>td:nth-child(5)]:opacity-100"
          }
          locale={{ emptyText: t("inspect.emptyRules") }}
        />
      </PanelTable>

      <Collapse
        items={[
          {
            key: "api",
            label: t("inspect.ctxHelp"),
            children: (
              <pre className="m-0 whitespace-pre-wrap text-sm">{apiReference}</pre>
            ),
          },
          {
            key: "examples",
            label: t("inspect.luaExamples"),
            children: (
              <div className="flex flex-col gap-4">
                {examples.map((ex) => (
                  <div key={ex.id} className="flex flex-col gap-1">
                    <Typography.Text strong>{ex.title}</Typography.Text>
                    <Typography.Text type="secondary">{ex.description}</Typography.Text>
                    <pre className="m-0 overflow-x-auto rounded bg-black/5 p-3 text-xs dark:bg-white/5">
                      {ex.script}
                    </pre>
                    <Button size="small" onClick={() => insertExampleAsNewRule(ex)}>
                      {t("inspect.insertNewRule")}
                    </Button>
                  </div>
                ))}
              </div>
            ),
          },
        ]}
      />

      <Modal
        title={editKey ? t("inspect.editRule") : t("inspect.newRule")}
        open={modalOpen}
        onCancel={() => setModalOpen(false)}
        width={720}
        footer={
          <Space wrap>
            <Button onClick={() => setModalOpen(false)}>{t("common.cancel")}</Button>
            <Button loading={scriptValidateLoading} onClick={() => void validateModalScript()}>
              {t("inspect.validateCode")}
            </Button>
            <Button
              type="primary"
              loading={scriptValidateLoading}
              onClick={() => void saveModal()}
            >
              OK
            </Button>
          </Space>
        }
        {...scrollableModalProps}
      >
        <ProxyInspectRuleFormFields form={form} ruleType={ruleType} />
      </Modal>
    </div>
  );
}