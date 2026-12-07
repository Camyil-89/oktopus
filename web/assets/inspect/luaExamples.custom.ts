/**
 * Собственные шаблоны инспекции (ваш форк / деплой).
 * Элементы показываются первыми в списке «Примеры Lua» и в выборе шаблона в модалке правила.
 *
 * id — уникальный латиницей (a-z, цифры, дефис).
 * script — обязательна function inspect(ctx).
 */
import type { InspectLuaExample } from "@/assets/inspect/inspectLuaExample";

export const INSPECT_LUA_CUSTOM_EXAMPLES: InspectLuaExample[] = [
  // Пример (раскомментируйте и измените под себя):
  // {
  //   id: "org-upload-heuristic",
  //   title: "Отправка файла (эвристика организации)",
  //   description: "POST/PUT/PATCH: multipart, бинарные и медиа Content-Type, имена из тела.",
  //   script: `function inspect(ctx)
  //   return false
  // end`,
  // },
];