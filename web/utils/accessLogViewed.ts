import {
  setProxyAccessLogViewed,
  setProxyAccessLogViewedBatch,
} from "@/api/proxy";

const listeners = new Set<() => void>();

function notify() {
  listeners.forEach((fn) => fn());
}

export function notifyAccessLogViewedChanged(): void {
  notify();
}

export function subscribeAccessLogViewed(listener: () => void): () => void {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

export async function markAccessLogRecordViewed(id: string): Promise<void> {
  const trimmed = id.trim();
  if (!trimmed) {
    return;
  }
  await setProxyAccessLogViewed({ id: trimmed, viewed: true });
  notify();
}

export async function clearAccessLogViewed(id: string): Promise<void> {
  const trimmed = id.trim();
  if (!trimmed) {
    return;
  }
  await setProxyAccessLogViewed({ id: trimmed, viewed: false });
  notify();
}

export async function markAccessLogRecordsViewed(ids: string[]): Promise<void> {
  const unique = [...new Set(ids.map((id) => id.trim()).filter(Boolean))];
  if (!unique.length) {
    return;
  }
  await setProxyAccessLogViewedBatch({ ids: unique, viewed: true });
  notify();
}