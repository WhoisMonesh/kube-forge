import type { UpdateChangeEntry, UpdateStatus } from "./api";

declare const __BUILD_ID__: string;
declare const __KF_VERSION__: string;
declare const __KF_COMMIT__: string;

const REPO = "WhoisMonesh/kube-forge";
const BRANCH = typeof __KF_WASM_BRANCH__ === "string" && __KF_WASM_BRANCH__ ? __KF_WASM_BRANCH__ : "dev";
const API_BASE = "https://api.github.com";

interface VersionManifest {
  repo?: string;
  channel?: string;
  branch?: string;
  version: string;
  commit: string;
  buildId: string;
  builtAt?: string;
  bankCount?: number;
  questionCount?: number;
  assets?: {
    wasm?: string;
    wasmSha256?: string;
    wasmExec?: string;
    wasmExecSha256?: string;
    banks?: string;
    banksSha256?: string;
  };
  changelog?: UpdateChangeEntry[];
}

function classifyCommit(msg: string): string {
  const l = msg.toLowerCase();
  if (l.startsWith("fix")) return "fix";
  if (l.startsWith("feat")) return "feat";
  if (l.startsWith("perf")) return "perf";
  if (l.startsWith("docs")) return "docs";
  if (l.startsWith("test")) return "test";
  return "chore";
}

function baseUrl(): string {
  const b = import.meta.env.BASE_URL || "/";
  return b.endsWith("/") ? b : b + "/";
}

function currentCommit(): string {
  if (typeof __KF_COMMIT__ === "string" && __KF_COMMIT__) return __KF_COMMIT__;
  if (typeof __BUILD_ID__ === "string" && __BUILD_ID__) return __BUILD_ID__.slice(0, 7);
  return "";
}

function currentVersion(): string {
  if (typeof __KF_VERSION__ === "string" && __KF_VERSION__) return __KF_VERSION__;
  return "0.7.1";
}

async function sha256Hex(data: ArrayBuffer): Promise<string> {
  const digest = await crypto.subtle.digest("SHA-256", data);
  return Array.from(new Uint8Array(digest), (b) => b.toString(16).padStart(2, "0")).join("");
}

async function verifySha256(data: ArrayBuffer, expected: string | undefined, label: string): Promise<void> {
  if (!expected) return;
  const actual = await sha256Hex(data);
  if (actual.toLowerCase() !== expected.toLowerCase()) {
    throw new Error(`${label} integrity check failed (SHA-256 mismatch).`);
  }
}

function sameCommit(a: string, b: string): boolean {
  const al = a.toLowerCase();
  const bl = b.toLowerCase();
  if (!al || !bl) return false;
  return al.startsWith(bl) || bl.startsWith(al);
}

export async function checkWasmUpdate(): Promise<UpdateStatus> {
  const curVer = currentVersion();
  const curSha = currentCommit();
  const status: UpdateStatus = {
    repo: REPO,
    channel: BRANCH === "main" ? "stable" : "nightly",
    branch: BRANCH,
    mode: "wasm",
    currentVersion: curVer,
    currentCommit: curSha,
    latestVersion: curVer,
    latestCommit: curSha,
    updateAvailable: false,
    canDirectApply: true,
    applyMethod: "wasm-reload",
    manualCommand: "Hard-refresh browser (Cmd/Ctrl+Shift+R)",
    lastCheckedAt: new Date().toISOString(),
    state: "idle",
  };

  let remoteManifest: VersionManifest | null = null;
  let errors: string[] = [];

  // 1. Check live deployed GitHub Pages version.json manifest (no-store).
  try {
    const res = await fetch(`${baseUrl()}version.json?t=${Date.now()}`, { cache: "no-store" });
    if (res.ok) {
      remoteManifest = (await res.json()) as VersionManifest;
      if (remoteManifest.version) status.latestVersion = remoteManifest.version;
      if (remoteManifest.commit) status.latestCommit = remoteManifest.commit;
      if (Array.isArray(remoteManifest.changelog) && remoteManifest.changelog.length > 0) {
        status.changelog = remoteManifest.changelog;
        status.latestTitle = remoteManifest.changelog[0].title;
      }
      if (remoteManifest.commit && curSha) {
        if (!sameCommit(remoteManifest.commit, curSha)) {
          status.updateAvailable = true;
        }
      } else if (remoteManifest.buildId && typeof __BUILD_ID__ === "string" && remoteManifest.buildId !== __BUILD_ID__) {
        status.updateAvailable = true;
      }
    }
  } catch (e: unknown) {
    errors.push(e instanceof Error ? e.message : "manifest unreachable");
  }

  // 2. Query GitHub API only if version.json didn't load or backoff window expired (avoids 403 noise).
  const backoffKey = "kf.ota.ghCommitsBackoff";
  const backoffUntil = Number(localStorage.getItem(backoffKey) || "0") || 0;
  if (!remoteManifest && Date.now() >= backoffUntil) try {
    const ghRes = await fetch(`${API_BASE}/repos/${REPO}/commits?sha=${BRANCH}&per_page=8`, {
      headers: { Accept: "application/vnd.github+json" },
    });
    if (ghRes.status === 403 || ghRes.status === 429) {
      localStorage.setItem(backoffKey, String(Date.now() + 60 * 60 * 1000));
    } else if (ghRes.ok) {
      const items = (await ghRes.json()) as Array<{
        sha: string;
        html_url: string;
        commit: { message: string; author: { name: string; date: string } };
      }>;
      if (items.length > 0) {
        const headSha = items[0].sha.slice(0, 7);
        const ghChanges: UpdateChangeEntry[] = [];
        for (const it of items) {
          const s = it.sha.slice(0, 7);
          if (curSha && sameCommit(it.sha, curSha) && ghChanges.length > 0) break;
          const title = (it.commit.message || "").split("\n")[0].trim();
          ghChanges.push({
            sha: s,
            title,
            author: it.commit.author?.name,
            date: it.commit.author?.date,
            url: it.html_url,
            kind: classifyCommit(title),
          });
        }
        if (ghChanges.length > 0) {
          status.changelog = ghChanges;
          status.latestTitle = ghChanges[0].title;
        }
        if (!remoteManifest) {
          status.latestCommit = headSha;
        }
        if (curSha && !sameCommit(headSha, curSha)) {
          status.updateAvailable = true;
          status.latestCommit = headSha;
        }
      }
    }
  } catch (e: unknown) {
    if (!remoteManifest) {
      errors.push(e instanceof Error ? e.message : "GitHub API unreachable");
    }
  }

  if (status.updateAvailable && curSha && status.latestCommit) {
    status.compareUrl = `https://github.com/${REPO}/compare/${curSha}...${status.latestCommit}`;
  } else {
    status.compareUrl = `https://github.com/${REPO}/commits/${BRANCH}`;
  }

  if (!remoteManifest && errors.length > 0) {
    status.checkError = errors.join("; ");
  }

  return status;
}

export async function applyWasmUpdate(
  onProgress: (step: string, logLine: string) => void
): Promise<void> {
  const base = baseUrl();

  onProgress("Fetching live release manifest...", "Checking version.json (no-store)");
  const mRes = await fetch(`${base}version.json?t=${Date.now()}`, { cache: "no-store" });
  if (!mRes.ok) {
    throw new Error(`version.json returned HTTP ${mRes.status} — the new Pages deploy may still be finishing.`);
  }
  const manifest = (await mRes.json()) as VersionManifest;
  if (
    manifest.buildId &&
    typeof __BUILD_ID__ === "string" &&
    manifest.buildId === __BUILD_ID__
  ) {
    throw new Error(
      "The latest commit is pushed, and GitHub Pages is still building the new WASM bundle. Please retry in ~1 minute."
    );
  }
  const tag = encodeURIComponent(manifest.buildId || manifest.commit || String(Date.now()));

  // Pre-verify WASM binary magic bytes (\0asm) before purging caches so partial deploys never break the tab.
  const wasmRel = manifest.assets?.wasm || "wasm/kf-engine.wasm";
  onProgress("Verifying updated Go/WASM engine...", `Downloading ${wasmRel}?v=${tag}`);
  const wRes = await fetch(`${base}${wasmRel}?v=${tag}`, { cache: "no-store" });
  if (!wRes.ok) {
    throw new Error(`Failed to fetch ${wasmRel} (HTTP ${wRes.status})`);
  }
  const wBuf = await wRes.arrayBuffer();
  const bytes = new Uint8Array(wBuf.slice(0, 4));
  if (!(bytes[0] === 0x00 && bytes[1] === 0x61 && bytes[2] === 0x73 && bytes[3] === 0x6d)) {
    throw new Error("Downloaded WASM payload failed integrity check (invalid magic bytes).");
  }
  await verifySha256(wBuf, manifest.assets?.wasmSha256, "WASM payload");
  onProgress("Verified WASM binary integrity.", `WASM OK (${(wBuf.byteLength / 1024 / 1024).toFixed(2)} MB)`);

  // Pre-verify banks bundle JSON.
  const banksRel = manifest.assets?.banks || "wasm/banks.json";
  onProgress("Verifying updated question banks...", `Checking ${banksRel}?v=${tag}`);
  const bRes = await fetch(`${base}${banksRel}?v=${tag}`, { cache: "no-store" });
  if (!bRes.ok) {
    throw new Error(`Failed to fetch ${banksRel} (HTTP ${bRes.status})`);
  }
  const bBuf = await bRes.arrayBuffer();
  await verifySha256(bBuf, manifest.assets?.banksSha256, "Question bank bundle");
  let bJson: { banks?: unknown[] };
  try { bJson = JSON.parse(new TextDecoder().decode(bBuf)) as { banks?: unknown[] }; } catch { throw new Error("Downloaded banks.json is not valid JSON."); }
  if (!Array.isArray(bJson.banks) || bJson.banks.length === 0) {
    throw new Error("Downloaded banks.json failed integrity check.");
  }
  onProgress("Verified question banks.", `Banks OK (${bJson.banks.length} banks)`);

  // Purge stale Cache Storage entries (never touching localStorage or Tabernetes OPFS/IndexedDB!).
  onProgress("Clearing stale browser caches...", "Purging kf-ota caches (preserving localStorage & cluster state)");
  if ("caches" in window) {
    const keys = await caches.keys();
    await Promise.all(keys.filter((k) => k.startsWith("kf-ota-")).map((k) => caches.delete(k)));
  }

  // Ask active Service Worker to purge cache and activate newest version.
  if ("serviceWorker" in navigator) {
    try {
      const reg = await navigator.serviceWorker.getRegistration();
      if (reg) {
        await reg.update().catch(() => {});
        const sw = reg.waiting || reg.active;
        if (sw) {
          sw.postMessage({ type: "KF_PURGE_OTA_CACHE" });
          sw.postMessage({ type: "KF_SKIP_WAITING" });
        }
      }
    } catch {
      // Ignore SW errors in restricted browsing modes.
    }
  }

  onProgress("Reloading into updated build...", `Switching to v${manifest.version} (${manifest.commit})`);
  const next = new URL(window.location.href);
  next.searchParams.set("ota", tag);
  window.location.replace(next.toString());
}

export function registerOtaServiceWorker(): void {
  if (!("serviceWorker" in navigator)) return;
  const doReg = () => {
    navigator.serviceWorker.register(`${baseUrl()}sw.js`).catch(() => {
      // Non-fatal if blocked by browser policy or dev server.
    });
  };
  if (document.readyState === "complete") {
    doReg();
  } else {
    window.addEventListener("load", doReg, { once: true });
  }
}

export function stripOtaQueryParam(): void {
  try {
    const u = new URL(window.location.href);
    if (u.searchParams.has("ota")) {
      u.searchParams.delete("ota");
      window.history.replaceState({}, "", u.toString());
    }
  } catch {
    // ignore
  }
}
