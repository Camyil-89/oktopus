"use client";

import type { InspectLuaExample } from "@/assets/inspect/inspectLuaExample";
import { useTranslation } from "@/contexts/LocaleContext";
import { Select } from "antd";
import { useMemo } from "react";

/** Только поля, которые трогает picker — совместимо с FormInstance<ProxyInspectRuleDraft>. */
export type InspectLuaTemplateForm = {
  setFieldsValue: (values: { script?: string; name?: string }) => void;
  getFieldValue: (name: "name" | "script") => unknown;
};

type InspectLuaTemplatePickerProps = {
  examples: InspectLuaExample[];
  form: InspectLuaTemplateForm;
  disabled?: boolean;
};

export function InspectLuaTemplatePicker({
  examples,
  form,
  disabled,
}: InspectLuaTemplatePickerProps) {
  const { t } = useTranslation();

  const options = useMemo(
    () =>
      examples.map((ex) => ({
        value: ex.id,
        label: ex.title,
      })),
    [examples],
  );

  const apply = (exampleId: string) => {
    const ex = examples.find((e) => e.id === exampleId);
    if (!ex) return;
    form.setFieldsValue({ script: ex.script });
    const name = form.getFieldValue("name");
    if (typeof name !== "string" || name.trim() === "") {
      form.setFieldsValue({ name: ex.title });
    }
  };

  if (examples.length === 0) return null;

  return (
    <Select
      className="mb-3"
      allowClear
      disabled={disabled}
      placeholder={t("inspect.pickTemplate")}
      options={options}
      onChange={(id) => {
        if (id) apply(id);
      }}
    />
  );
}