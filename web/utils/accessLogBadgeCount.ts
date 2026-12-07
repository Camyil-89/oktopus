/** Отображение счётчика в журнале: 1…8 как есть, от 9 — «9+». */
export function formatAccessLogBadgeCount(count: number): string | null {
  if (!Number.isFinite(count) || count <= 0) {
    return null;
  }
  if (count >= 9) {
    return "9+";
  }
  return String(count);
}