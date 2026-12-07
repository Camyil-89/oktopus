export type StaticUserRow = {
  key: string;
  lineNo: number;
  login: string;
  password: string;
  raw: string;
  invalid?: boolean;
};

export type StaticUserEntry = {
  login: string;
  password: string;
};

/** Строки login:password построчно; пустые и # — комментарии (как на бэке). */
export function parseStaticUsersLines(content: string): StaticUserRow[] {
  const lines = content.split(/\r?\n/);
  const rows: StaticUserRow[] = [];
  const seen = new Set<string>();
  let seq = 0;

  for (let i = 0; i < lines.length; i++) {
    const lineNo = i + 1;
    const trimmed = lines[i].trim();
    if (!trimmed || trimmed.startsWith("#")) {
      continue;
    }
    const colon = trimmed.indexOf(":");
    if (colon < 1) {
      rows.push({
        key: `bad-${lineNo}`,
        lineNo,
        login: trimmed,
        password: "",
        raw: trimmed,
        invalid: true,
      });
      continue;
    }
    const login = trimmed.slice(0, colon);
    const password = trimmed.slice(colon + 1);
    seq += 1;
    if (seen.has(login)) {
      rows.push({
        key: `dup-${lineNo}-${seq}`,
        lineNo,
        login,
        password,
        raw: trimmed,
        invalid: true,
      });
      continue;
    }
    seen.add(login);
    rows.push({
      key: `row-${login}`,
      lineNo,
      login,
      password,
      raw: trimmed,
    });
  }

  return rows;
}

export function staticUserEntriesFromText(content: string): StaticUserEntry[] {
  return parseStaticUsersLines(content)
    .filter((row) => !row.invalid)
    .map((row) => ({ login: row.login, password: row.password }));
}

export function staticUsersTextFromEntries(entries: StaticUserEntry[]): string {
  if (entries.length === 0) {
    return "";
  }
  return entries.map((e) => `${e.login}:${e.password}`).join("\n");
}

export function hasValidStaticUserLine(content: string): boolean {
  return staticUserEntriesFromText(content).length > 0;
}

export function countInvalidStaticUserLines(content: string): number {
  return parseStaticUsersLines(content).filter((row) => row.invalid).length;
}