"use client";

import { AccessLogCountBadge } from "@/assets/components/accessLog/AccessLogCountBadge";
import type { TranslateFn } from "@/i18n/translate";
import {
  ACCESS_LOG_SEGMENT_LABEL_KEYS,
  ACCESS_LOG_SEGMENTS,
  type AccessLogSegment,
} from "@/utils/accessLogSegment";
import { Tabs } from "antd";

type AccessLogSegmentTabsProps = {
  activeKey: AccessLogSegment;
  onChange: (segment: AccessLogSegment) => void;
  t: TranslateFn;
  unreadSignalsCount?: number;
};

export function AccessLogSegmentTabs({
  activeKey,
  onChange,
  t,
  unreadSignalsCount = 0,
}: AccessLogSegmentTabsProps) {
  return (
    <Tabs
      activeKey={activeKey}
      onChange={(key) => onChange(key as AccessLogSegment)}
      tabBarStyle={{ marginBottom: 0 }}
      items={ACCESS_LOG_SEGMENTS.map((key) => ({
        key,
        label:
          key === "attacks" && unreadSignalsCount > 0 ? (
            <span className="inline-flex items-center gap-1.5">
              {t(ACCESS_LOG_SEGMENT_LABEL_KEYS[key])}
              <AccessLogCountBadge
                count={unreadSignalsCount}
                variant="tab"
                title={t("accessLog.unreadSignalsBadgeTitle")}
              />
            </span>
          ) : (
            t(ACCESS_LOG_SEGMENT_LABEL_KEYS[key])
          ),
      }))}
    />
  );
}