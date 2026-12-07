"use client";

import { AccessLogCountBadge } from "@/assets/components/accessLog/AccessLogCountBadge";
import type { ProxyAccessLogRow } from "@/types/accessLog";
import { accessLogRowSignalCount } from "@/utils/accessLogSignals";
import { useTranslation } from "@/contexts/LocaleContext";

type AccessLogCreatedAtCellProps = {
  row: ProxyAccessLogRow;
};

export function AccessLogCreatedAtCell({ row }: AccessLogCreatedAtCellProps) {
  const { t } = useTranslation();
  const signalCount = accessLogRowSignalCount(row);
  const unread = signalCount > 0 && !row.viewed;

  return (
    <span className="inline-flex min-w-[10rem] items-center gap-2">
      {unread ? (
        <span
          className="h-2 w-2 shrink-0 rounded-full bg-sky-400 shadow-[0_0_6px_rgba(56,189,248,0.65)]"
          title={t("accessLog.unreadRecord")}
        />
      ) : (
        <span className="h-2 w-2 shrink-0" aria-hidden />
      )}
      <span className="tabular-nums">
        {new Date(row.created_at).toLocaleString()}
      </span>
      <AccessLogCountBadge count={signalCount} variant="row" />
    </span>
  );
}