"use client";

import type { InspectLuaExample } from "@/assets/inspect/inspectLuaExample";
import { useTranslation } from "@/contexts/LocaleContext";
import { Select } from "antd";
import type { FormInstance } from "antd";
import { useMemo } from "react";

type InspectLuaTemplatePickerProps = {
  examples: InspectLuaExample[];
  form: FormInstance<{ name?: string; script?: string }>;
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