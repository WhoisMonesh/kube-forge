import { useCallback, useEffect, useRef, useState } from "react";
import { api, type UpdateStatus } from "./api";
import { isWasmMode } from "./wasmBridge";
import { applyWasmUpdate, checkWasmUpdate } from "./otaWasm";

const DISMISS_KEY = "kf.ota.dismissedCommit";
const AUTOPOP_KEY = "kf.ota.autoPoppedCommit";
const AUTO_CHECK_KEY = "kf.ota.autoCheck";
const CHECK_INTERVAL_MS = 2 * 60 * 1000;

function readAutoCheck(): boolean {
  try {
    return localStorage.getItem(AUTO_CHECK_KEY) !== "0";
  } catch {
    return true;
  }
}

function readDismissed(): string {
  try {
    return localStorage.getItem(DISMISS_KEY) || "";
  } catch {
    return "";
  }
}

function readAutoPopped(): string {
  try {
    return sessionStorage.getItem(AUTOPOP_KEY) || "";
  } catch {
    return "";
  }
}

function kindLabel(kind?: string): { text: string; cls: string } {
  switch (kind) {
    case "fix":
      return { text: "FIX", cls: "pill-green" };
    case "feat":
      return { text: "NEW", cls: "pill-blue" };
    case "perf":
      return { text: "PERF", cls: "pill-warn" };
    case "docs":
      return { text: "DOCS", cls: "" };
    case "test":
      return { text: "TEST", cls: "" };
    default:
      return { text: "UPD", cls: "" };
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
  dismissUpdate: () => Promise<void>;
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
  const [dismissed, setDismissed] = useState<string>(readDismissed);
  const watchingRestartRef = useRef(false);

  const setAutoCheck = (v: boolean) => {
    setAutoCheckState(v);
    try {
      localStorage.setItem(AUTO_CHECK_KEY, v ? "1" : "0");
    } catch {
      // ignore storage errors
    }
  };

  const checkNow = useCallback(async (force = false) => {
    setChecking(true);
    try {
      const st = isWasmMode()
        ? await checkWasmUpdate()
        : await api.updateStatus(force);
      setStatus(st);
      if (st.state === "updating") {
        setApplying(true);
      } else if (applying && (st.state === "updated" || st.state === "restart-required" || st.state === "error")) {
        setApplying(false);
        if (st.state === "updated") {
          window.setTimeout(() => window.location.reload(), 1200);
        }
      }
      // Automatically pop up the "New Version Available" suggestion modal once per new commit!
      if (
        st.updateAvailable &&
        st.latestCommit &&
        st.latestCommit !== readDismissed() &&
        st.latestCommit !== readAutoPopped()
      ) {
        try {
          sessionStorage.setItem(AUTOPOP_KEY, st.latestCommit);
        } catch {
          // ignore storage errors
        }
        setModalOpen(true);
      }
    } catch {
      // Keep UI clean when offline or behind air-gapped networks.
    } finally {
      setChecking(false);
    }
  }, [applying]);

  useEffect(() => {
    if (!autoCheck) return;
    checkNow(false);
    const id = window.setInterval(() => checkNow(false), CHECK_INTERVAL_MS);
    const onVis = () => {
      if (document.visibilityState === "visible") checkNow(false);
    };
    document.addEventListener("visibilitychange", onVis);
    return () => {
      window.clearInterval(id);
      document.removeEventListener("visibilitychange", onVis);
    };
  }, [autoCheck, checkNow]);

  // After triggering an upgrade (or copying CLI command), auto-detect restart onto the new commit.
  const startRestartWatcher = useCallback((oldCommit: string) => {
    if (watchingRestartRef.current) return;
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
      } catch {
        // Server is restarting; keep polling quietly.
      }
    }, 3000);
    window.setTimeout(() => {
      window.clearInterval(id);
      watchingRestartRef.current = false;
    }, 5 * 60 * 1000);
  }, []);

  // Poll rapidly while a direct OTA apply is running in local-go mode.
  useEffect(() => {
    if (isWasmMode() || status?.state !== "updating") return;
    const oldCommit = status.currentCommit;
    const id = window.setInterval(() => {
      api.updateStatus(false).then((st) => {
        setStatus(st);
        if (st.state !== "updating") {
          setApplying(false);
          if (st.state === "restart-required") {
            startRestartWatcher(oldCommit);
          } else if (st.state === "updated") {
            window.setTimeout(() => window.location.reload(), 1200);
          }
        }
      }).catch(() => {
        // Server likely re-execing into the upgraded binary — switch to restart watcher.
        startRestartWatcher(oldCommit);
      });
    }, 1000);
    return () => window.clearInterval(id);
  }, [status?.state, status?.currentCommit, startRestartWatcher]);

  const applyUpdate = useCallback(async () => {
    if (!status) return;
    setReloadMsg("");
    setModalOpen(true);

    if (isWasmMode()) {
      setApplying(true);
      setStatus((prev) => (prev ? { ...prev, state: "updating", step: "Starting browser OTA update...", error: "", log: [] } : prev));
      try {
        await applyWasmUpdate((step, logLine) => {
          const ts = new Date().toLocaleTimeString();
          setStatus((prev) =>
            prev
              ? { ...prev, state: "updating", step, log: [...(prev.log || []), `[${ts}] ${logLine}`] }
              : prev
          );
        });
      } catch (e: unknown) {
        setApplying(false);
        const msg = e instanceof Error ? e.message : String(e);
        setStatus((prev) => (prev ? { ...prev, state: "error", step: "Update failed", error: msg } : prev));
      }
      return;
    }

    if (status.canDirectApply) {
      setApplying(true);
      try {
        const st = await api.updateApply();
        setStatus(st);
      } catch (e: unknown) {
        setApplying(false);
        const msg = e instanceof Error ? e.message : String(e);
        setStatus((prev) => (prev ? { ...prev, state: "error", error: msg } : prev));
      }
      return;
    }

    // Container / standalone mode: copy command and watch for container restart.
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

  const dismissUpdate = useCallback(async () => {
    if (!status?.latestCommit) return;
    setDismissed(status.latestCommit);
    try {
      localStorage.setItem(DISMISS_KEY, status.latestCommit);
    } catch {
      // ignore storage errors
    }
    if (!isWasmMode()) {
      await api.updateDismiss(status.latestCommit).catch(() => {});
    }
    setModalOpen(false);
  }, [status?.latestCommit]);

  const copyCommand = useCallback(async () => {
    if (!status?.manualCommand) return;
    await navigator.clipboard?.writeText(status.manualCommand).catch(() => {});
    setCopied(true);
    window.setTimeout(() => setCopied(false), 2500);
    startRestartWatcher(status.currentCommit);
  }, [status?.manualCommand, status?.currentCommit, startRestartWatcher]);

  const reloadPage = useCallback(() => {
    window.location.reload();
  }, []);

  const showBanner = Boolean(
    status &&
      (status.updateAvailable || status.state === "updating" || status.state === "restart-required") &&
      (status.state !== "idle" || (status.latestCommit && status.latestCommit !== dismissed))
  );

  return {
    status,
    modalOpen,
    setModalOpen,
    checking,
    applying,
    copied,
    autoCheck,
    setAutoCheck,
    reloadMsg,
    showBanner,
    checkNow,
    applyUpdate,
    reloadBanks,
    dismissUpdate,
    copyCommand,
    reloadPage,
  };
}

export function UpdateVersionPill({ ctrl }: { ctrl: UpdateController }) {
  const st = ctrl.status;
  const label = st
    ? `v${st.currentVersion}${st.currentCommit ? ` · ${st.currentCommit}` : ""}`
    : "Updates";
  const hasUpdate = Boolean(st?.updateAvailable);

  return (
    <button
      className={`btn btn-ghost btn-sm ota-pill ${hasUpdate ? "ota-pill-update" : ""}`}
      onClick={() => {
        ctrl.setModalOpen(true);
        ctrl.checkNow(false);
      }}
      title={hasUpdate ? `Update available: ${st?.latestCommit}` : "Check for kube-forge updates"}
    >
      {hasUpdate && <span className="ota-dot" aria-hidden="true" />}
      <span>{hasUpdate ? `Update ${st?.latestCommit || ""}` : label}</span>
    </button>
  );
}

export function UpdateBanner({ ctrl }: { ctrl: UpdateController }) {
  const st = ctrl.status;
  if (!st || (!ctrl.showBanner && !ctrl.modalOpen)) return null;

  const isBusy = st.state === "updating" || ctrl.applying;
  const isRestart = st.state === "restart-required";
  const isUpdated = st.state === "updated";
  const changes = st.changelog || [];

  return (
    <>
      {ctrl.showBanner && !ctrl.modalOpen && (
        <div className="ota-banner" role="status">
          <div className="ota-banner-left">
            <span className="pill pill-blue">
              {isBusy
                ? "UPDATING..."
                : isRestart
                ? "RESTART READY"
                : st.channel === "nightly"
                ? "NIGHTLY UPDATE"
                : "UPDATE AVAILABLE"}
            </span>
            <span className="ota-banner-text">
              {isBusy
                ? st.step || "Applying update..."
                : isRestart
                ? `Updated to ${st.currentCommit}. Restart kf-server to activate changes.`
                : (
                  <>
                    <strong>v{st.latestVersion}</strong>
                    {st.latestCommit ? ` (${st.latestCommit})` : ""}
                    {st.latestTitle ? ` — ${st.latestTitle}` : " with fixes & improvements"}
                  </>
                )}
            </span>
          </div>
          <div className="ota-banner-actions">
            <button className="btn btn-ghost btn-sm" onClick={() => ctrl.setModalOpen(true)}>
              What&apos;s New
            </button>
            {isRestart || isUpdated ? (
              <button className="btn btn-primary btn-sm" onClick={ctrl.reloadPage}>
                Reload
              </button>
            ) : (
              <button className="btn btn-primary btn-sm" onClick={ctrl.applyUpdate} disabled={isBusy}>
                {isBusy ? "Upgrading..." : st.canDirectApply ? "Auto Upgrade" : "Get Update"}
              </button>
            )}
            {!isBusy && !isRestart && (
              <button
                className="btn btn-ghost btn-sm"
                onClick={ctrl.dismissUpdate}
                title="Skip this update until a newer commit is pushed"
              >
                Later
              </button>
            )}
          </div>
        </div>
      )}

      {ctrl.modalOpen && (
        <div className="dialog-backdrop" onClick={() => ctrl.setModalOpen(false)}>
          <div className="dialog ota-dialog" onClick={(e) => e.stopPropagation()}>
            <div className="row" style={{ justifyContent: "space-between" }}>
              <h2>{st.updateAvailable ? "New Version Available" : "kube-forge OTA Updates"}</h2>
              <span className={`pill ${st.updateAvailable ? "pill-blue" : "pill-green"}`}>
                {st.updateAvailable ? "Auto Upgrade Ready" : "Up to Date"}
              </span>
            </div>

            <div className="ota-meta-grid">
              <div>
                <div className="ota-meta-label">Installed</div>
                <div className="ota-meta-val">
                  v{st.currentVersion} {st.currentCommit && <code>{st.currentCommit}</code>}
                </div>
              </div>
              <div>
                <div className="ota-meta-label">Latest ({st.branch})</div>
                <div className="ota-meta-val">
                  v{st.latestVersion} {st.latestCommit && <code>{st.latestCommit}</code>}
                </div>
              </div>
              <div>
                <div className="ota-meta-label">Mode / Channel</div>
                <div className="ota-meta-val">
                  {st.mode} · {st.channel}
                </div>
              </div>
            </div>

            {st.checkError && (
              <div className="callout callout-warn" style={{ fontSize: "0.82rem" }}>
                Could not reach GitHub ({st.checkError}). Offline labs continue normally.
              </div>
            )}

            {st.state === "error" && st.error && (
              <div className="callout callout-danger" style={{ fontSize: "0.82rem" }}>
                {st.error}
              </div>
            )}

            {(isBusy || isRestart || isUpdated) && st.step && (
              <div className={`callout ${isUpdated || isRestart ? "callout-ok" : "callout-info"}`} style={{ fontSize: "0.84rem" }}>
                <strong>{st.step}</strong>
              </div>
            )}

            {st.log && st.log.length > 0 && (
              <pre className="ota-log">{st.log.join("\n")}</pre>
            )}

            {changes.length > 0 && (
              <div className="ota-changelog">
                <div className="row" style={{ justifyContent: "space-between", marginBottom: "0.35rem" }}>
                  <strong style={{ fontSize: "0.84rem" }}>Latest fixes &amp; improvements</strong>
                  {st.compareUrl && (
                    <a href={st.compareUrl} target="_blank" rel="noreferrer" className="muted" style={{ fontSize: "0.78rem" }}>
                      View diff on GitHub ↗
                    </a>
                  )}
                </div>
                <ul className="ota-change-list">
                  {changes.slice(0, 8).map((c) => {
                    const k = kindLabel(c.kind);
                    return (
                      <li key={c.sha} className="ota-change-item">
                        <span className={`pill ${k.cls}`} style={{ fontSize: "0.66rem", padding: "0.1rem 0.4rem" }}>
                          {k.text}
                        </span>
                        <span className="ota-change-title">{c.title}</span>
                        <a href={c.url || st.compareUrl} target="_blank" rel="noreferrer" className="muted">
                          <code>{c.sha}</code>
                        </a>
                      </li>
                    );
                  })}
                </ul>
              </div>
            )}

            {!st.canDirectApply && (
              <div className="ota-cli-box">
                <div className="ota-meta-label">One-command atomic update (auto-rollback + restarts &amp; refreshes browser)</div>
                <div className="row" style={{ gap: "0.5rem", marginTop: "0.3rem" }}>
                  <code className="ota-cli-cmd">{st.manualCommand}</code>
                  <button className="btn btn-primary btn-sm" onClick={ctrl.copyCommand}>
                    {ctrl.copied ? "Copied! Watching..." : "Copy"}
                  </button>
                </div>
                <div className="row" style={{ gap: "0.5rem", marginTop: "0.5rem" }}>
                  <button className="btn btn-ghost btn-sm" onClick={ctrl.reloadBanks}>
                    Hot-Reload Banks
                  </button>
                  {ctrl.reloadMsg && <span className="muted" style={{ fontSize: "0.78rem" }}>{ctrl.reloadMsg}</span>}
                </div>
              </div>
            )}

            <div className="row" style={{ justifyContent: "space-between", fontSize: "0.8rem" }}>
              <label className="row" style={{ gap: "0.35rem", cursor: "pointer" }}>
                <input
                  type="checkbox"
                  checked={ctrl.autoCheck}
                  onChange={(e) => ctrl.setAutoCheck(e.target.checked)}
                />
                <span className="muted">Auto-check for updates</span>
              </label>
              <span className="muted">
                {st.lastCheckedAt ? `Checked ${new Date(st.lastCheckedAt).toLocaleTimeString()}` : ""}
              </span>
            </div>

            <div className="dialog-actions">
              <button className="btn btn-ghost btn-sm" onClick={() => ctrl.checkNow(true)} disabled={ctrl.checking || isBusy}>
                {ctrl.checking ? "Checking..." : "Check Now"}
              </button>
              {st.updateAvailable && !isBusy && (
                <button className="btn btn-ghost btn-sm" onClick={ctrl.dismissUpdate}>
                  Skip This Update
                </button>
              )}
              {isRestart || isUpdated ? (
                <button className="btn btn-primary btn-sm" onClick={ctrl.reloadPage}>
                  Reload Page
                </button>
              ) : st.updateAvailable && st.canDirectApply ? (
                <button className="btn btn-primary btn-sm" onClick={ctrl.applyUpdate} disabled={isBusy}>
                  {isBusy ? "Upgrading..." : "Auto Upgrade Now"}
                </button>
              ) : null}
              <button className="btn btn-ghost btn-sm" onClick={() => ctrl.setModalOpen(false)}>
                Close
              </button>
            </div>
          </div>
        </div>
      )}
    </>
  );
}
