"use client";

import { formatAccessLogBadgeCount } from "@/utils/accessLogBadgeCount";

type AccessLogCountBadgeProps = {
  count: number;
  /** tab — янтарный; row — компактный на строке; detail — в заголовке вкладки */
  variant?: "tab" | "row" | "detail";
  title?: string;
};

const variantClass: Record<NonNullable<AccessLogCountBadgeProps["variant"]>, string> = {
  tab: "min-w-[1.35rem] rounded-full bg-amber-500/90 px-1.5 py-px text-[11px] font-semibold leading-tight text-black",
  row: "min-w-[1.25rem] rounded-full bg-amber-500/85 px-1.5 py-px text-[10px] font-semibold leading-tight text-black",
  detail:
    "min-w-[1.35rem] rounded-full bg-red-500/85 px-1.5 py-px text-[11px] font-semibold leading-tight text-white",
};

export function AccessLogCountBadge({
  count,
  variant = "row",
  title,
}: AccessLogCountBadgeProps) {
  const label = formatAccessLogBadgeCount(count);
  if (!label) {
    return null;
  }
  return (
    <span
      className={`inline-flex items-center justify-center tabular-nums ${variantClass[variant]}`}
      title={title}
    >
      {label}
    </span>
  );
}