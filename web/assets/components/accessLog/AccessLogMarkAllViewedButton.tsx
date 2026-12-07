"use client";

import { markAllProxyAccessLogUnviewedSignals } from "@/api/proxy";
import { notifyAccessLogViewedChanged } from "@/utils/accessLogViewed";
import { CheckOutlined } from "@ant-design/icons";
import { App, Button } from "antd";
import { useState } from "react";
import { useTranslation } from "@/contexts/LocaleContext";

type AccessLogMarkAllViewedButtonProps = {
  instanceId?: string;
  unreadCount: number;
  onMarked?: () => void;
};

export function AccessLogMarkAllViewedButton({
  instanceId,
  unreadCount,
  onMarked,
}: AccessLogMarkAllViewedButtonProps) {
  const { t } = useTranslation();
  const { message, modal } = App.useApp();
  const [loading, setLoading] = useState(false);

  const runMarkAll = async () => {
    setLoading(true);
    try {
      const res = await markAllProxyAccessLogUnviewedSignals(instanceId);
      notifyAccessLogViewedChanged();
      message.success(
        t("accessLog.markAllViewedDone", { count: res.updated }),
      );
      onMarked?.();
    } catch {
      message.error(t("accessLog.markAllViewedFailed"));
    } finally {
      setLoading(false);
    }
  };

  const onClick = () => {
    if (unreadCount <= 0) {
      return;
    }
    const scope = instanceId?.trim()
      ? t("accessLog.markAllViewedConfirmScopeInstance")
      : t("accessLog.markAllViewedConfirmScopeAll");
    modal.confirm({
      title: t("accessLog.markAllViewedConfirmTitle"),
      content: t("accessLog.markAllViewedConfirmContent", { scope }),
      okText: t("accessLog.markAllViewed"),
      cancelText: t("common.cancel"),
      onOk: () => runMarkAll(),
    });
  };

  return (
    <Button
      icon={<CheckOutlined />}
      loading={loading}
      disabled={unreadCount <= 0}
      onClick={onClick}
    >
      {t("accessLog.markAllViewed")}
    </Button>
  );
}