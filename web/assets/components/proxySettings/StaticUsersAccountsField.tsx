"use client";

import { scrollableModalProps } from "@/assets/modals/modalConfig";
import { useTranslation } from "@/contexts/LocaleContext";
import { generateRandomPassword } from "@/utils/generateRandomPassword";
import {
  countInvalidStaticUserLines,
  parseStaticUsersLines,
  staticUserEntriesFromText,
  staticUsersTextFromEntries,
  type StaticUserEntry,
  type StaticUserRow,
} from "@/utils/parseStaticUsers";
import { App, Button, Form, Input, Modal, Popconfirm, Space, Table, Typography } from "antd";
import type { ColumnsType } from "antd/es/table";
import { useCallback, useMemo, useState } from "react";

const PAGE_SIZE = 20;

type StaticUsersAccountsFieldProps = {
  value?: string;
  onChange?: (value: string) => void;
};

type SingleFormValues = {
  login: string;
  password: string;
};

export function StaticUsersAccountsField({
  value = "",
  onChange,
}: StaticUsersAccountsFieldProps) {
  const { t } = useTranslation();
  const { message } = App.useApp();
  const rows = useMemo(() => parseStaticUsersLines(value), [value]);

  const [singleOpen, setSingleOpen] = useState(false);
  const [singleMode, setSingleMode] = useState<"add" | "edit">("add");
  const [editLogin, setEditLogin] = useState<string | null>(null);
  const [singleForm] = Form.useForm<SingleFormValues>();

  const [pasteOpen, setPasteOpen] = useState(false);
  const [pasteDraft, setPasteDraft] = useState("");

  const emitEntries = useCallback(
    (entries: StaticUserEntry[]) => {
      onChange?.(staticUsersTextFromEntries(entries));
    },
    [onChange],
  );

  const openAdd = useCallback(() => {
    setSingleMode("add");
    setEditLogin(null);
    singleForm.resetFields();
    setSingleOpen(true);
  }, [singleForm]);

  const openEdit = useCallback(
    (row: StaticUserRow) => {
      if (row.invalid) {
        setPasteOpen(true);
        setPasteDraft(value);
        return;
      }
      setSingleMode("edit");
      setEditLogin(row.login);
      singleForm.setFieldsValue({ login: row.login, password: row.password });
      setSingleOpen(true);
    },
    [singleForm, value],
  );

  const openPaste = useCallback(() => {
    setPasteDraft(value);
    setPasteOpen(true);
  }, [value]);

  const deleteLogin = useCallback(
    (login: string) => {
      const entries = staticUserEntriesFromText(value).filter((e) => e.login !== login);
      emitEntries(entries);
    },
    [emitEntries, value],
  );

  const fillGeneratedPassword = useCallback(() => {
    singleForm.setFieldsValue({ password: generateRandomPassword() });
  }, [singleForm]);

  const submitSingle = async () => {
    const vals = await singleForm.validateFields();
    const login = vals.login.trim();
    const password = vals.password;
    const entries = staticUserEntriesFromText(value);

    if (singleMode === "add") {
      if (entries.some((e) => e.login === login)) {
        message.error(t("proxy.accountsDuplicateLogin"));
        return;
      }
      emitEntries([...entries, { login, password }]);
    } else if (editLogin) {
      if (login !== editLogin && entries.some((e) => e.login === login)) {
        message.error(t("proxy.accountsDuplicateLogin"));
        return;
      }
      emitEntries(
        entries.map((e) =>
          e.login === editLogin ? { login, password } : e,
        ),
      );
    }

    setSingleOpen(false);
  };

  const submitPaste = () => {
    const invalid = countInvalidStaticUserLines(pasteDraft);
    if (invalid > 0) {
      message.error(t("proxy.accountsPasteInvalid", { count: invalid }));
      return;
    }
    const entries = staticUserEntriesFromText(pasteDraft);
    if (entries.length === 0) {
      message.error(t("proxy.accountsRequired"));
      return;
    }
    onChange?.(staticUsersTextFromEntries(entries));
    setPasteOpen(false);
  };

  const columns: ColumnsType<StaticUserRow> = useMemo(
    () => [
      {
        title: "№",
        width: 52,
        align: "right",
        render: (_v, row) => rows.findIndex((r) => r.key === row.key) + 1,
      },
      {
        title: t("proxy.accountsLogin"),
        dataIndex: "login",
        ellipsis: true,
        render: (login: string, row) =>
          row.invalid ? (
            <Typography.Text type="danger">{login}</Typography.Text>
          ) : (
            login
          ),
      },
      {
        title: t("proxy.accountsPassword"),
        dataIndex: "password",
        ellipsis: true,
        render: (password: string, row) =>
          row.invalid ? (
            <Typography.Text type="secondary">{t("common.emDash")}</Typography.Text>
          ) : (
            password
          ),
      },
      {
        title: t("common.actions"),
        key: "actions",
        width: 160,
        render: (_v, row) =>
          row.invalid ? (
            <Button type="link" size="small" onClick={openPaste}>
              {t("proxy.accountsPasteList")}
            </Button>
          ) : (
            <Space size="small">
              <Button type="link" size="small" onClick={() => openEdit(row)}>
                {t("proxy.accountsChange")}
              </Button>
              <Popconfirm
                title={t("proxy.accountsDeleteConfirm", { login: row.login })}
                onConfirm={() => deleteLogin(row.login)}
                okText={t("common.delete")}
                cancelText={t("common.cancel")}
                okButtonProps={{ danger: true }}
              >
                <Button type="link" size="small" danger>
                  {t("common.delete")}
                </Button>
              </Popconfirm>
            </Space>
          ),
      },
    ],
    [deleteLogin, openEdit, openPaste, rows, t],
  );

  return (
    <div className="flex flex-col gap-3">
      <div className="flex flex-row flex-wrap gap-2">
        <Button type="primary" onClick={openAdd}>
          {t("common.add")}
        </Button>
        <Button onClick={openPaste}>{t("proxy.accountsPasteList")}</Button>
      </div>

      <Table<StaticUserRow>
        size="small"
        columns={columns}
        dataSource={rows}
        pagination={{
          pageSize: PAGE_SIZE,
          showSizeChanger: false,
          hideOnSinglePage: true,
        }}
        locale={{ emptyText: t("proxy.accountsTableEmpty") }}
      />

      <Modal
        title={
          singleMode === "add"
            ? t("proxy.accountsAddTitle")
            : t("proxy.accountsEditTitle")
        }
        open={singleOpen}
        onCancel={() => setSingleOpen(false)}
        onOk={() => void submitSingle()}
        okText={t("common.ok")}
        cancelText={t("common.cancel")}
        destroyOnClose
        {...scrollableModalProps}
      >
        <Form form={singleForm} layout="vertical" className="pt-2">
          <Form.Item
            name="login"
            label={t("proxy.accountsLogin")}
            rules={[
              { required: true, message: t("common.enterUsername") },
              { whitespace: true, message: t("common.enterUsername") },
            ]}
          >
            <Input placeholder={t("common.enterUsername")} autoComplete="off" />
          </Form.Item>
          <Form.Item label={t("proxy.accountsPassword")}>
            <div className="flex w-full flex-row gap-2">
              <div className="min-w-0 flex-1">
                <Form.Item name="password" noStyle>
                  <Input.Password
                    placeholder={t("common.enterPassword")}
                    autoComplete="new-password"
                    className="w-full"
                  />
                </Form.Item>
              </div>
              <Button onClick={fillGeneratedPassword}>
                {t("proxy.accountsGeneratePassword")}
              </Button>
            </div>
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title={t("proxy.accountsPasteTitle")}
        open={pasteOpen}
        onCancel={() => setPasteOpen(false)}
        onOk={submitPaste}
        okText={t("common.ok")}
        cancelText={t("common.cancel")}
        width={560}
        destroyOnClose
        {...scrollableModalProps}
      >
        <Input.TextArea
          value={pasteDraft}
          onChange={(e) => setPasteDraft(e.target.value)}
          rows={12}
          placeholder={"user:password\nuser2:password2"}
          className="mt-2 font-mono text-[13px]"
        />
      </Modal>
    </div>
  );
}