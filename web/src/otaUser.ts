const SKIPPED_KEY = "kf.ota.skippedKey";
const SNOOZE_KEY = "kf.ota.snoozeUntil";
const LAST_SEEN_BUILD_KEY = "kf.ota.lastSeenBuild";
export const SNOOZE_MS = 30 * 60 * 1000;

export function readLastSeenBuild(): string {
  try {
    return localStorage.getItem(LAST_SEEN_BUILD_KEY) || "";
  } catch {
    return "";
  }
}

export function writeLastSeenBuild(key: string): void {
  try {
    localStorage.setItem(LAST_SEEN_BUILD_KEY, key);
  } catch {
    // ignore storage errors
  }
}

export function makeUpdateKey(version?: string, commit?: string): string {
  const v = (version || "").replace(/^v/, "").trim();
  const c = (commit || "").trim();
  return `${v}@${c}`;
}

export function isNewerSemver(latest?: string, current?: string): boolean {
  const parse = (s?: string) =>
    (s || "")
      .replace(/^v/i, "")
      .split("-")[0]
      .split(".")
      .map((n) => parseInt(n, 10) || 0);
  const a = parse(latest);
  const b = parse(current);
  for (let i = 0; i < Math.max(a.length, b.length, 3); i++) {
    const x = a[i] ?? 0;
    const y = b[i] ?? 0;
    if (x > y) return true;
    if (x < y) return false;
  }
  return false;
}

export function readSkippedKey(): string {
  try {
    return localStorage.getItem(SKIPPED_KEY) || "";
  } catch {
    return "";
  }
}

export function writeSkippedKey(key: string): void {
  try {
    localStorage.setItem(SKIPPED_KEY, key);
  } catch {
    // ignore storage errors
  }
}

export function readSnoozeUntil(): number {
  try {
    return Number(localStorage.getItem(SNOOZE_KEY) || "0") || 0;
  } catch {
    return 0;
  }
}

export function snoozeUpdate(ms = SNOOZE_MS): void {
  try {
    localStorage.setItem(SNOOZE_KEY, String(Date.now() + ms));
  } catch {
    // ignore storage errors
  }
}

export function isSnoozed(): boolean {
  return Date.now() < readSnoozeUntil();
}

export interface GitHubReleaseInfo {
  version: string;
  tag: string;
  url: string;
  name?: string;
}

const GH_CACHE_KEY = "kf.ota.ghReleaseCache";
const GH_BACKOFF_KEY = "kf.ota.ghBackoffUntil";
const GH_CACHE_TTL_MS = 30 * 60 * 1000;
const GH_BACKOFF_MS = 60 * 60 * 1000;

export async function fetchLatestGitHubRelease(repo = "WhoisMonesh/kube-forge", force = false): Promise<GitHubReleaseInfo | null> {
  try {
    const backoffUntil = Number(localStorage.getItem(GH_BACKOFF_KEY) || "0") || 0;
    if (Date.now() < backoffUntil) return null;
    if (!force) {
      const rawCache = localStorage.getItem(GH_CACHE_KEY);
      if (rawCache) {
        const parsed = JSON.parse(rawCache) as { ts: number; data: GitHubReleaseInfo };
        if (parsed?.data && Date.now() - parsed.ts < GH_CACHE_TTL_MS) {
          return parsed.data;
        }
      }
    }
    const res = await fetch(`https://api.github.com/repos/${repo}/releases/latest`, {
      cache: "no-store",
      headers: { Accept: "application/vnd.github+json" },
    });
    if (res.status === 403 || res.status === 429) {
      const resetSec = Number(res.headers.get("X-RateLimit-Reset") || "0");
      const resetMs = resetSec > 0 ? resetSec * 1000 : Date.now() + GH_BACKOFF_MS;
      const clamped = Math.max(Date.now() + 15 * 60 * 1000, Math.min(resetMs, Date.now() + 2 * GH_BACKOFF_MS));
      localStorage.setItem(GH_BACKOFF_KEY, String(clamped));
      return null;
    }
    if (!res.ok) return null;
    const data = await res.json();
    const tag = String(data.tag_name || "").trim();
    if (!tag) return null;
    const info: GitHubReleaseInfo = {
      tag,
      version: tag.replace(/^v/i, ""),
      url: String(data.html_url || `https://github.com/${repo}/releases/latest`),
      name: data.name ? String(data.name) : undefined,
    };
    localStorage.setItem(GH_CACHE_KEY, JSON.stringify({ ts: Date.now(), data: info }));
    return info;
  } catch {
    return null;
  }
}
