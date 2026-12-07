"use client";

import { AccessLogCountBadge } from "@/assets/components/accessLog/AccessLogCountBadge";
import {
  ACCESS_LOG_EMPTY_FILTERS,
  type AccessLogFiltersValues,
} from "@/assets/modals/AccessLogFiltersModal";
import { useAccessLogUnreadSignalsCount } from "@/assets/hooks/useAccessLogUnreadSignalsCount";
import { useTranslation } from "@/contexts/LocaleContext";

type AccessLogNavUnreadBadgeProps = {
  instanceId?: string;
  filters?: AccessLogFiltersValues;
};

/** Бейдж непросмотренных признаков для пункта навигации (sidebar). */
export function AccessLogNavUnreadBadge({
  instanceId,
  filters = ACCESS_LOG_EMPTY_FILTERS,
}: AccessLogNavUnreadBadgeProps) {
  const { t } = useTranslation();
  const count = useAccessLogUnreadSignalsCount(filters, instanceId, 0);

  return (
    <AccessLogCountBadge
      count={count}
      variant="tab"
      title={t("accessLog.unreadSignalsBadgeTitle")}
    />
  );
}