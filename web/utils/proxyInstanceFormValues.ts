import type { ProxyInstance } from "@/types/proxy";
import {
  staticUserEntriesFromText,
  staticUsersTextFromEntries,
} from "@/utils/parseStaticUsers";

export type ProxyInstanceFormValues = {
  enabled: boolean;
  listen: string;
  connect_mode: string;
  auth_enabled: boolean;
  auth_static_users: string;
  auth_realm: string;
  auth_backend: string;
  auth_cache_ttl_minutes: number;
  ldap_url: string;
  ldap_base_dn: string;
  ldap_bind_dn: string;
  ldap_bind_password?: string;
};

function normalizeCacheMinutes(value: unknown): number {
  if (typeof value === "number" && !Number.isNaN(value)) {
    return value;
  }
  if (value === null || value === undefined || value === "") {
    return 0;
  }
  const n = Number(value);
  return Number.isNaN(n) ? 0 : n;
}

function normalizeStaticUsersText(raw: unknown): string {
  return staticUsersTextFromEntries(
    staticUserEntriesFromText(String(raw ?? "")),
  );
}

export function snapshotProxyInstanceFormValues(
  s: ProxyInstance,
): ProxyInstanceFormValues {
  return normalizeProxyInstanceFormValues({
    enabled: s.enabled,
    listen: s.listen,
    connect_mode: s.connect_mode,
    auth_enabled: s.auth_enabled,
    auth_static_users: s.auth_static_users,
    auth_realm: s.auth_realm,
    auth_backend: s.auth_backend,
    auth_cache_ttl_minutes: s.auth_cache_ttl_minutes,
    ldap_url: s.ldap_url,
    ldap_base_dn: s.ldap_base_dn,
    ldap_bind_dn: s.ldap_bind_dn,
  });
}

export function normalizeProxyInstanceFormValues(
  v: Partial<ProxyInstanceFormValues>,
): ProxyInstanceFormValues {
  return {
    enabled: Boolean(v.enabled),
    listen: String(v.listen ?? "").trim(),
    connect_mode: String(v.connect_mode ?? "tunnel"),
    auth_enabled: Boolean(v.auth_enabled),
    auth_static_users: normalizeStaticUsersText(v.auth_static_users),
    auth_realm: String(v.auth_realm ?? "").trim(),
    auth_backend: String(v.auth_backend ?? "ldap"),
    auth_cache_ttl_minutes: normalizeCacheMinutes(v.auth_cache_ttl_minutes),
    ldap_url: String(v.ldap_url ?? "").trim(),
    ldap_base_dn: String(v.ldap_base_dn ?? "").trim(),
    ldap_bind_dn: String(v.ldap_bind_dn ?? "").trim(),
  };
}

const COMPARE_KEYS: (keyof ProxyInstanceFormValues)[] = [
  "enabled",
  "listen",
  "connect_mode",
  "auth_enabled",
  "auth_static_users",
  "auth_realm",
  "auth_backend",
  "auth_cache_ttl_minutes",
  "ldap_url",
  "ldap_base_dn",
  "ldap_bind_dn",
];

export function proxyInstanceFormDirty(
  current: Partial<ProxyInstanceFormValues>,
  baseline: ProxyInstanceFormValues,
): boolean {
  const password = current.ldap_bind_password;
  if (typeof password === "string" && password.trim() !== "") {
    return true;
  }
  const normalized = normalizeProxyInstanceFormValues(current);
  for (const key of COMPARE_KEYS) {
    if (normalized[key] !== baseline[key]) {
      return true;
    }
  }
  return false;
}