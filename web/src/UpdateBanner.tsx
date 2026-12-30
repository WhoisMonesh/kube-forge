import { useCallback, useEffect, useRef, useState } from "react";
import { api, type UpdateStatus } from "./api";
import { isWasmMode } from "./wasmBridge";
import { checkWasmUpdate } from "./otaWasm";
import {
  fetchLatestGitHubRelease,
  isNewerSemver,
  isSnoozed,
  makeUpdateKey,
  readSkippedKey,
  snoozeUpdate,
  writeSkippedKey,
} from "./otaUser";

const AUTO_CHECK_KEY = "kf.ota.autoCheck";
const CHECK_INTERVAL_MS = 60 * 1000;

function readAutoCheck(): boolean {
  try {
    return localStorage.getItem(AUTO_CHECK_KEY) !== "0";
  } catch {
    return true;
  }
}

function kindLabel(kind?: string): { text: string; cls: string } {
  switch (kind) {
    case "fix": return { text: "FIX", cls: "pill-green" };
    case "feat": return { text: "NEW", cls: "pill-blue" };
    case "perf": return { text: "PERF", cls: "pill-warn" };
    case "docs": return { text: "DOCS", cls: "" };
    case "test": return { text: "TEST", cls: "" };
    default: return { text: "UPD", cls: "" };
  }
}

export interface UpdateController {
  status: UpdateStatus | null;
  modalOpen: boolean;
  setModalOpen: (v: boolean) => void;
  checking: boolean;
  applying: boolean;
  copied: boolean;
  autoCheck: boolean;
  setAutoCheck: (v: boolean) => void;
  reloadMsg: string;
  showBanner: boolean;
  checkNow: (force?: boolean) => Promise<void>;
  applyUpdate: () => Promise<void>;
  reloadBanks: () => Promise<void>;
  remindLater: () => void;
  skipVersion: () => Promise<void>;
  copyCommand: () => Promise<void>;
  reloadPage: () => void;
}

export function useOtaUpdater(): UpdateController {
  const [status, setStatus] = useState<UpdateStatus | null>(null);
  const [modalOpen, setModalOpen] = useState(false);
  const [checking, setChecking] = useState(false);
  const [applying, setApplying] = useState(false);
  const [copied, setCopied] = useState(false);
  const [reloadMsg, setReloadMsg] = useState("");
  const [autoCheck, setAutoCheckState] = useState<boolean>(readAutoCheck);
  const [skippedKey, setSkippedKey] = useState<string>(readSkippedKey);
  const watchingRestartRef = useRef(false);

  const setAutoCheck = (v: boolean) => {
    setAutoCheckState(v);
    try { localStorage.setItem(AUTO_CHECK_KEY, v ? "1" : "0"); } catch { /* ignore */ }
  };

  const maybeAutoOpen = useCallback((st: UpdateStatus, forceOpen = false) => {
    if (!st.updateAvailable) return;
    const key = makeUpdateKey(st.latestVersion, st.latestCommit);
    if (forceOpen) { setModalOpen(true); return; }
    if (key === readSkippedKey()) return;
    if (isSnoozed()) return;
    setModalOpen(true);
  }, []);

  const checkNow = useCallback(async (force = false) => {
    setChecking(true);
    try {
      let st: UpdateStatus | null = null;
      if (isWasmMode()) {
        st = await checkWasmUpdate().catch(() => null);
      } else {
        st = await api.updateStatus(force).catch(() => null);
      }

      const curVer = st?.currentVersion || (typeof __KF_VERSION__ !== "undefined" ? __KF_VERSION__ : "0.7.1");
      const curCommit = st?.currentCommit || (typeof __KF_COMMIT__ !== "undefined" ? __KF_COMMIT__ : "");
      if (!isWasmMode() && (!st || !st.updateAvailable)) {
        const gh = await fetchLatestGitHubRelease("WhoisMonesh/kube-forge");
        if (gh && isNewerSemver(gh.version, curVer)) {
          st = {
            repo: "WhoisMonesh/kube-forge",
            channel: st?.channel || (isWasmMode() ? "nightly" : "stable"),
            branch: st?.branch || (isWasmMode() ? "dev" : "main"),
            mode: st?.mode || (isWasmMode() ? "wasm" : "standalone"),
            currentVersion: curVer,
            currentCommit: curCommit,
            latestVersion: gh.version,
            latestCommit: st?.latestCommit || gh.tag,
            latestTitle: gh.name || `Release ${gh.tag}`,
            releaseUrl: gh.url,
            updateAvailable: true,
            updateReason: "release",
            canDirectApply: Boolean(st?.canDirectApply),
            canSelfUpdate: Boolean(st?.canSelfUpdate || st?.canDirectApply),
            applyMethod: st?.applyMethod || (isWasmMode() ? "wasm-reload" : "cli-update"),
            manualCommand: st?.manualCommand || "kube-forge update",
            changelog: st?.changelog || [],
            lastCheckedAt: new Date().toISOString(),
            state: st?.state || "idle",
          };
        }
      }

      if (st) {
        setStatus(st);
        if (st.state === "updating") {
          setApplying(true);
        } else if (applying && (st.state === "updated" || st.state === "restart-required" || st.state === "error")) {
          setApplying(false);
          if (st.state === "updated") window.setTimeout(() => window.location.reload(), 1200);
        }
        maybeAutoOpen(st, force);
      }
    } finally {
      setChecking(false);
    }
  }, [applying, maybeAutoOpen]);

  useEffect(() => {
    if (!autoCheck) return;
    checkNow(false);
    const id = window.setInterval(() => checkNow(false), CHECK_INTERVAL_MS);
    const onVis = () => { if (document.visibilityState === "visible") checkNow(false); };
    const onFocus = () => checkNow(false);
    const onManual = () => checkNow(true);
    document.addEventListener("visibilitychange", onVis);
    window.addEventListener("focus", onFocus);
    window.addEventListener("kf-check-updates", onManual);
    return () => {
      window.clearInterval(id);
      document.removeEventListener("visibilitychange", onVis);
      window.removeEventListener("focus", onFocus);
      window.removeEventListener("kf-check-updates", onManual);
    };
  }, [autoCheck, checkNow]);

  const startRestartWatcher = useCallback((oldCommit: string) => {
    if (isWasmMode() || watchingRestartRef.current) return;
    watchingRestartRef.current = true;
    const id = window.setInterval(async () => {
      try {
        const res = await fetch("/api/info", { cache: "no-store" });
        if (!res.ok) return;
        const info = await res.json();
        if (info.commit && oldCommit && info.commit !== oldCommit) {
          window.clearInterval(id);
          watchingRestartRef.current = false;
          window.location.reload();
        }
      } catch { /* restarting */ }
    }, 3000);
    window.setTimeout(() => { window.clearInterval(id); watchingRestartRef.current = false; }, 5 * 60 * 1000);
  }, []);

  useEffect(() => {
    if (isWasmMode() || status?.state !== "updating") return;
    const oldCommit = status.currentCommit;
    const id = window.setInterval(() => {
      api.updateStatus(false).then((st) => {
        setStatus(st);
        if (st.state !== "updating") {
          setApplying(false);
          if (st.state === "restart-required") startRestartWatcher(oldCommit);
          else if (st.state === "updated") window.setTimeout(() => window.location.reload(), 1200);
        }
      }).catch(() => startRestartWatcher(oldCommit));
    }, 1000);
    return () => window.clearInterval(id);
  }, [status?.state, status?.currentCommit, startRestartWatcher]);

  const applyUpdate = useCallback(async () => {
    if (!status) return;
    setReloadMsg("");
    setModalOpen(true);

    if (status.mode === "wasm" || isWasmMode()) {
      if ("caches" in window) {
        const keys = await caches.keys().catch(() => []);
        await Promise.all(keys.map((k) => caches.delete(k).catch(() => {})));
      }
      if ("serviceWorker" in navigator) {
        const regs = await navigator.serviceWorker.getRegistrations().catch(() => []);
        await Promise.all(regs.map((r) => r.update().catch(() => {})));
      }
      window.location.reload();
      return;
    }

    if (status.canDirectApply) {
      setApplying(true);
      try {
        setStatus(await api.updateApply());
      } catch (e: unknown) {
        setApplying(false);
        setStatus((prev) => (prev ? { ...prev, state: "error", error: e instanceof Error ? e.message : String(e) } : prev));
      }
      return;
    }

    await navigator.clipboard?.writeText(status.manualCommand).catch(() => {});
    setCopied(true);
    window.setTimeout(() => setCopied(false), 3000);
    startRestartWatcher(status.currentCommit);
  }, [status, startRestartWatcher]);

  const reloadBanks = useCallback(async () => {
    setReloadMsg("Reloading banks...");
    try {
      const r = await api.updateReloadBanks();
      setReloadMsg(`Hot-reloaded ${r.bankCount} banks (${r.totalQuestions} questions).`);
    } catch (e: unknown) {
      setReloadMsg(e instanceof Error ? e.message : "Failed to reload banks.");
    }
  }, []);

  const remindLater = useCallback(() => { snoozeUpdate(); setModalOpen(false); }, []);

  const skipVersion = useCallback(async () => {
    if (!status) return;
    const key = makeUpdateKey(status.latestVersion, status.latestCommit);
    writeSkippedKey(key);
    setSkippedKey(key);
    if (!isWasmMode()) await api.updateDismiss(status.latestCommit).catch(() => {});
    setModalOpen(false);
  }, [status]);

  const copyCommand = useCallback(async () => {
    if (!status?.manualCommand) return;
    await navigator.clipboard?.writeText(status.manualCommand).catch(() => {});
    setCopied(true);
    window.setTimeout(() => setCopied(false), 2500);
    startRestartWatcher(status.currentCommit);
  }, [status?.manualCommand, status?.currentCommit, startRestartWatcher]);

  const reloadPage = useCallback(() => window.location.reload(), []);

  const currentKey = status ? makeUpdateKey(status.latestVersion, status.latestCommit) : "";
  const showBanner = Boolean(
    status &&
      (status.updateAvailable || status.state === "updating" || status.state === "restart-required") &&
      (status.state !== "idle" || currentKey !== skippedKey)
  );

  return {
    status, modalOpen, setModalOpen, checking, applying, copied,
    autoCheck, setAutoCheck, reloadMsg, showBanner,
    checkNow, applyUpdate, reloadBanks, remindLater, skipVersion, copyCommand, reloadPage,
  };
}

export function UpdateVersionPill({ ctrl }: { ctrl: UpdateController }) {
  const st = ctrl.status;
  if (!st) return null;
  const label = st.updateAvailable
    ? `Update v${st.latestVersion}`
    : `v${st.currentVersion}${st.currentCommit ? ` · ${st.currentCommit}` : ""}`;
  return (
    <button
      className={`btn btn-sm ${st.updateAvailable ? "btn-primary" : ""}`}
      title="Check for kube-forge updates"
      onClick={() => {
        ctrl.setModalOpen(true);
        if (!st.updateAvailable) void ctrl.checkNow(true);
      }}
    >
      {st.updateAvailable ? `↑ ${label}` : label}
    </button>
  );
}

export function UpdateBanner({ ctrl }: { ctrl: UpdateController }) {
  const st = ctrl.status;
  if (!st) return null;

  return (
    <>
      {ctrl.showBanner && !ctrl.modalOpen && (
        <button
          onClick={() => ctrl.setModalOpen(true)}
          style={{
            position: "fixed",
            right: 18,
            bottom: 18,
            zIndex: 900,
            background: "linear-gradient(135deg, #2563eb, #0ea5e9)",
            color: "#ffffff",
            border: "1px solid rgba(186,230,253,0.45)",
            borderRadius: 999,
            padding: "9px 16px",
            fontSize: 12.5,
            fontWeight: 700,
            boxShadow: "0 10px 28px rgba(0,0,0,0.4)",
            cursor: "pointer",
          }}
        >
          ↑ Update v{st.latestVersion}
        </button>
      )}

      {ctrl.modalOpen && (
        <div className="modal-backdrop" onClick={() => ctrl.setModalOpen(false)}>
          <div className="modal" style={{ width: "min(620px, 94vw)", maxHeight: "86vh", overflow: "auto" }} onClick={(e) => e.stopPropagation()}>
            <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: 10 }}>
              <div>
                <h3 style={{ margin: 0 }}>
                  {st.updateAvailable ? `New Version Available — v${st.latestVersion}` : "kube-forge is Up to Date"}
                </h3>
                <div style={{ fontSize: 12, opacity: 0.75 }}>
                  Current: v{st.currentVersion} ({st.currentCommit || "local"}) · Latest: v{st.latestVersion} ({st.latestCommit || "—"})
                  {st.updateReason ? ` · ${st.updateReason}` : ""}
                </div>
              </div>
              <button className="btn btn-sm" onClick={() => ctrl.setModalOpen(false)}>×</button>
            </div>

            {st.changelog && st.changelog.length > 0 && (
              <div style={{ background: "var(--surface-raised, var(--bg))", color: "var(--text)", border: "1px solid var(--border)", borderRadius: 8, padding: 10, marginBottom: 12, maxHeight: 220, overflow: "auto" }}>
                <div style={{ fontSize: 11.5, opacity: 0.7, marginBottom: 6 }}>What&apos;s New</div>
                {st.changelog.map((c, i) => {
                  const kl = kindLabel(c.kind);
                  return (
                    <div key={i} style={{ display: "flex", gap: 8, alignItems: "center", padding: "3px 0", fontSize: 12.5 }}>
                      <span className={`pill ${kl.cls}`}>{kl.text}</span>
                      <span style={{ flex: 1 }}>{c.title}</span>
                      <span style={{ fontFamily: "monospace", opacity: 0.6, fontSize: 11 }}>{c.sha}</span>
                    </div>
                  );
                })}
              </div>
            )}

            {st.state === "updating" && <div style={{ marginBottom: 10, fontSize: 13, color: "#38bdf8" }}>{st.step || "Applying update..."}</div>}
            {st.error && <div style={{ marginBottom: 10, fontSize: 13, color: "#f87171" }}>{st.error}</div>}
            {ctrl.reloadMsg && <div style={{ marginBottom: 10, fontSize: 13, color: "#34d399" }}>{ctrl.reloadMsg}</div>}

            {!st.canDirectApply && st.mode !== "wasm" && st.updateAvailable && (
              <div style={{ background: "var(--surface-raised, var(--bg))", color: "var(--text)", border: "1px solid var(--border)", borderRadius: 8, padding: 10, marginBottom: 12, fontFamily: "monospace", fontSize: 12 }}>
                {st.manualCommand}
              </div>
            )}

            <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", flexWrap: "wrap", gap: 8 }}>
              <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }}>
                {st.updateAvailable ? (
                  <>
                    <button className="btn btn-sm btn-primary" disabled={ctrl.applying} onClick={() => void ctrl.applyUpdate()}>
                      {st.mode === "wasm"
                        ? "Reload Nightly"
                        : st.canDirectApply
                          ? ctrl.applying ? "Updating..." : "Update Now"
                          : ctrl.copied ? "Command Copied!" : "Show Update Command"}
                    </button>
                    <button className="btn btn-sm" onClick={ctrl.remindLater}>Remind Me Later (30m)</button>
                    <button className="btn btn-sm" onClick={() => void ctrl.skipVersion()}>Skip This Version</button>
                  </>
                ) : (
                  <button className="btn btn-sm btn-primary" disabled={ctrl.checking} onClick={() => void ctrl.checkNow(true)}>
                    {ctrl.checking ? "Checking..." : "Check Again"}
                  </button>
                )}
              </div>
              {st.releaseUrl && (
                <a href={st.releaseUrl} target="_blank" rel="noreferrer" style={{ fontSize: 12, color: "#38bdf8" }}>
                  Release notes ↗
                </a>
              )}
            </div>
          </div>
        </div>
      )}
    </>
  );
}
