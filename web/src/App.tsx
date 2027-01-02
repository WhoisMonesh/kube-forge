import { lazy, Suspense, useEffect, useMemo, useRef, useState } from "react";
import {
  api,
  type Analytics,
  type AppInfo,
  type Attempt,
  type BankSummary,
  type ChangedFileItem,
  type LabHealth,
  type LabNodes,
  type LabOverview,
  type PodLogs,
  type ProxyStats,
  type QuestionDetail,
  type QuestionResult,
  type Results,
  type SessionSnapshot,
  type SystemInfo,
} from "./api";
import { Markdown } from "./components/Markdown";
import { FileEditorModal } from "./components/FileEditorModal";
import { ReportIssueModal, installIssueErrorCapture } from "./components/ReportIssueModal";
installIssueErrorCapture();
import { CommandPaletteModal, SettingsModal, loadUISettings, type UISettings } from "./components/GlobalModals";
import { UpgradesPanel } from "./components/UpgradesPanel";
import { OperationsHub } from "./components/OperationsHub";
import { LabTopologyStudio } from "./components/LabTopologyStudio";
import { TerminalPane } from "./TerminalPane";
const TabernetesPane = lazy(() => import("./TabernetesPane").then((m) => ({ default: m.TabernetesPane })));
function hasRegistryMirror(): boolean {
  try { return Boolean(localStorage.getItem("kf.tabernetes.registry")); } catch { return false; }
}
import { isWasmMode } from "./wasmBridge";
import { UpdateBanner, UpdateVersionPill, useOtaUpdater } from "./UpdateBanner";

type Screen = "exams" | "mode" | "progress";
type Theme = "system" | "light" | "dark";

const CERT_NAMES: Record<string, string> = {
  CKA: "Certified Kubernetes Administrator",
  CKAD: "Certified Kubernetes Application Developer",
  CKS: "Certified Kubernetes Security Specialist",
  KCNA: "Kubernetes and Cloud Native Associate",
  KCSA: "Kubernetes and Cloud Native Security Associate",
  CAPSTONE: "Capstone SEV-1 Multi-Fault Outages",
};

function fmtDuration(sec: number): string {
  const m = Math.round(sec / 60);
  if (m >= 60) {
    const h = Math.floor(m / 60);
    const rem = m % 60;
    return rem ? `${h}h ${rem}m` : `${h}h`;
  }
  return `${m} min`;
}

function fmtClock(sec: number): string {
  const m = Math.floor(sec / 60);
  const s = sec % 60;
  return `${m}:${String(s).padStart(2, "0")}`;
}

export function App() {
  const [screen, setScreen] = useState<Screen>("exams");
  const [selectedBankId, setSelectedBankId] = useState<string | null>(null);
  const [banks, setBanks] = useState<BankSummary[]>([]);
  const [session, setSession] = useState<SessionSnapshot>({ state: "idle", durationSeconds: 0 });
  const [results, setResults] = useState<Results | null>(null);
  const [history, setHistory] = useState<Attempt[]>([]);
  const [sysInfo, setSysInfo] = useState<SystemInfo | null>(null);
  const [appInfo, setAppInfo] = useState<AppInfo | null>(null);
  const [labHealth, setLabHealth] = useState<LabHealth | null>(null);
  const [tipsOpen, setTipsOpen] = useState(false);
  const [tipsMd, setTipsMd] = useState("");
  const [notesOpen, setNotesOpen] = useState(false);
  const [noteText, setNoteText] = useState("");
  const [rightTab, setRightTab] = useState<"terminal" | "desktop" | "docs" | "cluster" | "tabernetes" | "topology">(
    isWasmMode() ? "tabernetes" : "terminal"
  );
  const [overview, setOverview] = useState<LabOverview | null>(null);
  const [nodesInfo, setNodesInfo] = useState<LabNodes | null>(null);
  const [overviewLoading, setOverviewLoading] = useState(false);
  const [overviewAuto, setOverviewAuto] = useState(true);
  const [overviewNS, setOverviewNS] = useState("all");
  const [overviewSearch, setOverviewSearch] = useState("");
  const [podLog, setPodLog] = useState<PodLogs | null>(null);
  const [podLogLoading, setPodLogLoading] = useState(false);
  const [checkAllMap, setCheckAllMap] = useState<Record<string, "correct" | "partial" | "failed">>({});
  const [checkingAll, setCheckingAll] = useState(false);
  const [paletteOpen, setPaletteOpen] = useState(false);
  const [bookmarks, setBookmarks] = useState<{ key: string; bankId: string; qid: string; title: string }[]>(() => {
    try {
      return JSON.parse(localStorage.getItem("kf.bookmarks") || "[]");
    } catch {
      return [];
    }
  });
  const [proxyStats, setProxyStats] = useState<ProxyStats | null>(null);
  const [analytics, setAnalytics] = useState<Analytics | null>(null);
  const [importMsg, setImportMsg] = useState("");
  const [seedMsg, setSeedMsg] = useState("");
  const [error, setError] = useState("");
  const [theme, setTheme] = useState<Theme>(() => (localStorage.getItem("kf.theme") as Theme) || "system");
  const ota = useOtaUpdater();
  const [uiSettings, setUiSettings] = useState<UISettings>(loadUISettings);
  const [settingsOpen, setSettingsOpen] = useState(false);
  const [reportOpen, setReportOpen] = useState(false);
  const [hubOpen, setHubOpen] = useState(false);
  const [editorPath, setEditorPath] = useState("");
  const [editorOpen, setEditorOpen] = useState(false);
  const [diffFiles, setDiffFiles] = useState<ChangedFileItem[]>([]);
  const [allStagedFiles, setAllStagedFiles] = useState<string[]>([]);
  const [diffCount, setDiffCount] = useState(0);
  const [diffModalOpen, setDiffModalOpen] = useState(false);
  const [paused, setPaused] = useState(false);
  const [pausedTotalSec, setPausedTotalSec] = useState(0);
  const pausedAtRef = useRef<number | null>(null);
  const [hintTier, setHintTier] = useState(0);
  const fileInputRef = useRef<HTMLInputElement>(null);
  const autoEndedRef = useRef(false);

  const refreshDiff = () => {
    api.systemDiffSummary()
      .then((d) => {
        setDiffFiles(d.files || []);
        setAllStagedFiles(d.all || []);
        setDiffCount(d.count || 0);
      })
      .catch(() => {});
  };

  const togglePause = () => {
    if (!paused) {
      pausedAtRef.current = Date.now();
      setPaused(true);
    } else {
      const delta = pausedAtRef.current ? Math.round((Date.now() - pausedAtRef.current) / 1000) : 0;
      pausedAtRef.current = null;
      setPausedTotalSec((prev) => prev + Math.max(0, delta));
      setPaused(false);
    }
  };

  const exportPIR = (res: Results) => {
    const failed = res.questions.filter((q) => q.verdict !== "correct");
    const lines = [
      `# Post-Incident Review — ${res.certification} (Seed: ${res.seed})`,
      ``,
      `- **Score:** ${res.percent}% (${res.earned}/${res.total} pts) — ${res.passed ? "PASSED" : "BELOW THRESHOLD"}`,
      `- **Mode:** ${res.mode}`,
      `- **Elapsed:** ${fmtClock(res.elapsedSeconds || 0)}`,
      ``,
      `## Missed / Partial Tasks (${failed.length})`,
      ...failed.flatMap((q) => [
        `### ${q.id} — ${q.title} (${q.earned}/${q.total} pts)`,
        ...(q.checks || []).filter((c) => !c.passed).map((c) => `- [ ] **${c.desc}**: ${c.message}`),
        ``,
      ]),
    ];
    const blob = new Blob([lines.join("\n")], { type: "text/markdown" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = `kube-forge-pir-${res.bankId}-${res.seed}.md`;
    a.click();
    URL.revokeObjectURL(url);
  };

  const extractQuestionFiles = (md?: string): string[] => {
    if (!md) return [];
    const seen = new Set<string>();
    const out: string[] = [];
    for (const raw of md.match(/\/opt\/course\/[A-Za-z0-9_.\-/]+/g) || []) {
      const clean = raw.replace(/[.,:;)`'"]+$/, "");
      if (clean && !clean.endsWith("/") && !seen.has(clean)) {
        seen.add(clean);
        out.push(clean);
      }
    }
    return out;
  };

  const canonicalLabKey = (fp: string) => {
    const idx = fp.indexOf("/course/");
    return idx >= 0 ? `/opt/course/${fp.slice(idx + 8)}` : fp;
  };

  const openFirstStagedFile = () => {
    const files = extractQuestionFiles(qDetail?.markdown);
    if (files.length > 0) {
      setEditorPath(files[0]);
      setEditorOpen(true);
      return;
    }
    setEditorPath("");
    setEditorOpen(true);
  };

  const renderGlobalModals = () => {
    const activeLabFiles = extractQuestionFiles(qDetail?.markdown);
    const activeLabKeySet = new Set(activeLabFiles.map(canonicalLabKey));
    const labScopedDiffFiles =
      session.state === "running" && qDetail
        ? diffFiles.filter((f) => activeLabKeySet.has(canonicalLabKey(f.path)))
        : diffFiles;
    return (
    <>
      <CommandPaletteModal
        open={paletteOpen}
        onClose={() => setPaletteOpen(false)}
        actions={[
          { label: "Open Settings", hint: "theme, presets, OTA", onRun: () => setSettingsOpen(true) },
          { label: "SRE Operations Hub", hint: "Sprints, Clusters, Security, Snapshots, Explain, War Room", onRun: () => setHubOpen(true) },
          { label: "Report Issue on GitHub", hint: "bug/feedback", onRun: () => setReportOpen(true) },
          { label: "Check for Updates", hint: "OTA", onRun: () => window.dispatchEvent(new Event("kf-check-updates")) },
          { label: "Modified Lab Files (Diff)", hint: `Δ ${diffCount} changed`, onRun: () => { refreshDiff(); setDiffModalOpen(true); } },
          ...(session.state === "running" && session.examType === "hands-on"
            ? [
                { label: "Inspect Staged File", hint: "View | Edit | Diff", onRun: openFirstStagedFile },
                { label: "Switch to Terminal", hint: "Pane", onRun: () => setRightTab(isWasmMode() ? "tabernetes" : "terminal") },
                { label: "Switch to Cluster Overview", hint: "Pane", onRun: () => setRightTab("cluster") },
                { label: "Switch to Docs & Proxy", hint: "Pane", onRun: () => setRightTab("docs") },
              ]
            : []),
          ...(session.state === "running" && session.helpAllowed
            ? [{ label: "Run Check All Tasks (Parallel)", hint: "Grading", onRun: runCheckAll }]
            : []),
          ...(session.state === "running" && session.bankId
            ? [{ label: "Open Exam Tips & Cheat Sheet", hint: "Tools", onRun: () => openTips(session.bankId!) }]
            : []),
          ...(session.state === "running"
            ? [{ label: "Toggle Scratchpad Notes", hint: "Tools", onRun: () => setNotesOpen((v) => !v) }]
            : []),
          { label: "Cycle Theme (System / Light / Dark)", hint: "Theme", onRun: cycleTheme },
          ...(session.state === "running" && session.durationSeconds > 0
            ? [{ label: paused ? "Resume Timer" : "Pause Timer", hint: "clock", onRun: togglePause }]
            : []),
          ...(session.state === "running"
            ? (session.questions || []).map((q, i) => ({
                label: `Task #${i + 1}: ${q.title}`,
                hint: q.domain,
                onRun: () => setActiveQ(i),
              }))
            : []),
        ]}
      />
      <SettingsModal open={settingsOpen} onClose={() => setSettingsOpen(false)} settings={uiSettings} onChange={setUiSettings} />
      <ReportIssueModal
        open={reportOpen}
        onClose={() => setReportOpen(false)}
        context={{ session, question: qDetail, liveCheck, appInfo, seedMsg }}
      />
      <OperationsHub
        open={hubOpen}
        onClose={() => setHubOpen(false)}
        onSessionChanged={() => { setActiveQ(0); refresh(); }}
        activeSessionRunning={session.state === "running"}
      />
      <FileEditorModal
        open={editorOpen}
        path={editorPath}
        labLabel={session.state === "running" ? qDetail?.id : undefined}
        allFiles={activeLabFiles}
        onSelectPath={(p) => setEditorPath(p)}
        onClose={() => setEditorOpen(false)}
        onSaved={(cnt) => { setDiffCount(cnt); refreshDiff(); }}
        onRecheck={
          qDetail && session.state === "running"
            ? () => {
                api.checkOne(qDetail.id).then((r) => {
                  setLiveCheck(r);
                  setCheckAllMap((m) => ({ ...m, [qDetail.id]: r.verdict }));
                  refreshDiff();
                });
              }
            : undefined
        }
      />
      {diffModalOpen && (
        <div className="modal-backdrop" onClick={() => setDiffModalOpen(false)}>
          <div className="modal" style={{ width: "min(620px, 94vw)", maxHeight: "82vh", overflow: "auto" }} onClick={(e) => e.stopPropagation()}>
            <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: 10 }}>
              <h3 style={{ margin: 0 }}>
                {session.state === "running" && qDetail ? `Lab Files — ${qDetail.id}` : `Modified Lab Files (Δ ${diffCount})`}
              </h3>
              <button className="btn btn-sm" onClick={() => setDiffModalOpen(false)}>Close</button>
            </div>
            {labScopedDiffFiles.length === 0 ? (
              <div style={{ opacity: 0.72, fontSize: 13 }}>
                {session.state === "running" && qDetail
                  ? `No files for ${qDetail.id} modified from initial staged baseline yet.`
                  : "No files modified from initial staged baseline yet."}
              </div>
            ) : (
              <div style={{ display: "grid", gap: 6 }}>
                {labScopedDiffFiles.map((f) => (
                  <div key={f.path} style={{ display: "flex", justifyContent: "space-between", alignItems: "center", background: "var(--surface-raised, #f8fafc)", border: "1px solid var(--border, #e2e8f0)", borderRadius: 8, padding: "8px 10px", gap: 10 }}>
                    <div style={{ minWidth: 0 }}>
                      <div style={{ fontFamily: "monospace", fontSize: 12, color: "var(--text)", wordBreak: "break-all" }}>{f.path}</div>
                      <div style={{ fontSize: 11, color: "var(--text-muted, #64748b)" }}>
                        {f.status} · <span style={{ color: "#16a34a", fontWeight: 600 }}>+{f.added}</span> / <span style={{ color: "#dc2626", fontWeight: 600 }}>-{f.removed}</span>
                      </div>
                    </div>
                    <button
                      className="btn btn-sm btn-primary"
                      onClick={() => { setDiffModalOpen(false); setEditorPath(f.path); setEditorOpen(true); }}
                    >
                      Open
                    </button>
                  </div>
                ))}
              </div>
            )}
            {(session.state === "running" && qDetail ? activeLabFiles : allStagedFiles).length > 0 && (
              <>
                <h4 style={{ margin: "14px 0 6px", fontSize: 12.5, opacity: 0.8 }}>
                  {session.state === "running" && qDetail
                    ? `Staged Files for ${qDetail.id} (${activeLabFiles.length})`
                    : `All Staged Files (${allStagedFiles.length})`}
                </h4>
                <div style={{ display: "grid", gap: 5 }}>
                  {(session.state === "running" && qDetail ? activeLabFiles : allStagedFiles).map((fp) => (
                    <div key={fp} style={{ display: "flex", justifyContent: "space-between", alignItems: "center", background: "var(--surface-raised, var(--bg))", border: "1px solid var(--border)", borderRadius: 8, padding: "6px 10px", gap: 10 }}>
                      <code style={{ fontSize: 11.5, color: "var(--text)", wordBreak: "break-all" }}>{fp}</code>
                      <button
                        className="btn btn-sm"
                        onClick={() => { setDiffModalOpen(false); setEditorPath(fp); setEditorOpen(true); }}
                      >
                        Open
                      </button>
                    </div>
                  ))}
                </div>
              </>
            )}
          </div>
        </div>
      )}
    </>
  );
  };

  // Mode screen controls
  const [pickedDomains, setPickedDomains] = useState<string[]>([]);
  const [seed, setSeed] = useState("");
  const [adaptive, setAdaptive] = useState(true);
  const [starting, setStarting] = useState(false);

  // Active exam controls
  const [activeQ, setActiveQ] = useState(0);
  const [qDetail, setQDetail] = useState<QuestionDetail | null>(null);
  const [viewed, setViewed] = useState<Set<string>>(new Set());
  const [flagged, setFlagged] = useState<Set<string>>(new Set());
  const [hint, setHint] = useState("");
  const [solution, setSolution] = useState("");
  const [liveCheck, setLiveCheck] = useState<QuestionResult | null>(null);
  const [confirmEnd, setConfirmEnd] = useState(false);
  const [helpOpen, setHelpOpen] = useState(false);
  const [tick, setTick] = useState(0);
  const [paneWidth, setPaneWidth] = useState(440);
  const dragging = useRef(false);

  useEffect(() => {
    const root = document.documentElement;
    if (theme === "system") root.removeAttribute("data-theme");
    else root.setAttribute("data-theme", theme);
    localStorage.setItem("kf.theme", theme);
  }, [theme]);

  const cycleTheme = () => {
    setTheme((t) => (t === "system" ? "light" : t === "light" ? "dark" : "system"));
  };

  const refresh = async () => {
    const [b, s, h, sy, inf, lh, an] = await Promise.all([
      api.banks(),
      api.session(),
      api.history(),
      api.system().catch(() => null),
      api.info().catch(() => null),
      api.labHealth().catch(() => null),
      api.analytics().catch(() => null),
    ]);
    setBanks(b.banks);
    setSession(s);
    setHistory(h.attempts);
    if (sy) setSysInfo(sy);
    if (inf) setAppInfo(inf);
    if (lh) setLabHealth(lh);
    if (an) setAnalytics(an);
    if (s.state === "running" && s.seed) {
      try {
        const saved = JSON.parse(localStorage.getItem(`kf.progress.${s.seed}`) || "{}");
        if (Array.isArray(saved.viewed)) setViewed(new Set(saved.viewed));
        if (Array.isArray(saved.flagged)) setFlagged(new Set(saved.flagged));
      } catch {
        // ignore corrupt storage
      }
    }
    if (s.state === "ended") {
      api.results().then(setResults).catch(() => {});
    }
  };

  useEffect(() => {
    refresh().catch((e) => setError(e.message));
  }, []);

  useEffect(() => {
    if (session.state !== "running" || paused) return;
    const t = setInterval(() => setTick((x) => x + 1), 1000);
    return () => clearInterval(t);
  }, [session.state, paused]);

  useEffect(() => {
    setHintTier(0);
    if (session.state === "running") refreshDiff();
  }, [qDetail?.id, session.state]);

  useEffect(() => {
    if (session.state !== "running") return;
    const onKey = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        setPaletteOpen((v) => !v);
        return;
      }
      if (e.key === "Escape" && paletteOpen) {
        setPaletteOpen(false);
        return;
      }
      if ((e.target as HTMLElement)?.closest(".terminal-pane, input, textarea")) return;
      if (e.key === "?") {
        setHelpOpen((v) => !v);
      } else if (e.key === "[") {
        setActiveQ((x) => Math.max(0, x - 1));
      } else if (e.key === "]") {
        setActiveQ((x) => Math.min((session.questions?.length || 1) - 1, x + 1));
      } else if (e.key === "f" && session.questions?.[activeQ]) {
        toggleFlag(session.questions[activeQ].id);
      } else if (e.key === "t" && session.bankId) {
        openTips(session.bankId);
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [session.state, session.questions, activeQ, session.bankId, paletteOpen]);

  const currentMeta = session.questions?.[activeQ];

  useEffect(() => {
    if (session.state !== "running" || !currentMeta) return;
    setHint("");
    setSolution("");
    setLiveCheck(null);
    setViewed((prev) => {
      const next = new Set(prev).add(currentMeta.id);
      if (session.seed) {
        try {
          localStorage.setItem(
            `kf.progress.${session.seed}`,
            JSON.stringify({ viewed: Array.from(next), flagged: Array.from(flagged) })
          );
        } catch {
          // ignore quota errors
        }
      }
      return next;
    });
    setNoteText(localStorage.getItem(`kf.note.${session.seed}.${currentMeta.id}`) || "");
    api.question(currentMeta.id).then(setQDetail).catch((e) => setError(e.message));
    if (session.examType === "hands-on") {
      api.focus(currentMeta.id)
        .then(() => {
          if (isWasmMode() && appInfo?.profile === "tabernetes-wasm") {
            setSeedMsg(`Tabernetes ready — ${currentMeta.id} files & live resources seeded`);
          } else if (!isWasmMode() && appInfo?.clusterReady) {
            setSeedMsg(`Isolated cluster ready — only ${currentMeta.id} resources are live`);
          }
          if (rightTab === "cluster") loadOverview();
        })
        .catch(() => {});
    } else {
      api.focus(currentMeta.id).catch(() => {});
    }
  }, [session.state, currentMeta?.id, session.seed]);

  const openTips = async (bankId: string) => {
    try {
      const d = await api.bankDetail(bankId);
      setTipsMd(d.tips || "No tips available for this bank yet.");
      setTipsOpen(true);
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : String(e));
    }
  };

  const replaySeed = async (bankId: string, replay: string) => {
    setSelectedBankId(bankId);
    setSeed(replay);
    setPickedDomains([]);
    await api.reset();
    setResults(null);
    setQDetail(null);
    setScreen("mode");
    await refresh();
  };

  // Drag resizer for hands-on split pane
  useEffect(() => {
    const onMove = (e: MouseEvent) => {
      if (!dragging.current) return;
      setPaneWidth(Math.min(720, Math.max(300, e.clientX)));
    };
    const onUp = () => {
      dragging.current = false;
      document.body.style.cursor = "";
    };
    window.addEventListener("mousemove", onMove);
    window.addEventListener("mouseup", onUp);
    return () => {
      window.removeEventListener("mousemove", onMove);
      window.removeEventListener("mouseup", onUp);
    };
  }, []);

  const selectedBank = useMemo(
    () => banks.find((b) => b.id === selectedBankId) || null,
    [banks, selectedBankId]
  );

  const bestByBank = useMemo(() => {
    const map: Record<string, { count: number; best: number; passed: boolean }> = {};
    for (const a of history) {
      if (a.mode === "sprint") continue;
      const cur = map[a.bankId] || { count: 0, best: 0, passed: false };
      cur.count++;
      if (a.percent > cur.best) cur.best = a.percent;
      if (a.passed) cur.passed = true;
      map[a.bankId] = cur;
    }
    return map;
  }, [history]);

  const weakestDomains = useMemo(() => {
    const agg: Record<string, { earned: number; total: number }> = {};
    for (const a of history) {
      for (const d of a.domains || []) {
        const cur = agg[d.domain] || { earned: 0, total: 0 };
        cur.earned += d.earned;
        cur.total += d.total;
        agg[d.domain] = cur;
      }
    }
    return Object.entries(agg)
      .map(([domain, v]) => ({ domain, pct: v.total ? Math.round((v.earned * 100) / v.total) : 0, ...v }))
      .sort((a, b) => a.pct - b.pct);
  }, [history]);

  const loadOverview = async () => {
    setOverviewLoading(true);
    try {
      const [ov, nd] = await Promise.all([api.labOverview(), api.labNodes().catch(() => null)]);
      setOverview(ov);
      if (nd) setNodesInfo(nd);
    } catch {
      // keep previous overview if transient error
    } finally {
      setOverviewLoading(false);
    }
  };

  const openPodLogs = async (ns: string, pod: string) => {
    setPodLogLoading(true);
    try {
      setPodLog(await api.podLogs(ns, pod, 80));
    } catch (e: unknown) {
      setPodLog({ ns, pod, logs: e instanceof Error ? e.message : String(e), error: "failed" });
    } finally {
      setPodLogLoading(false);
    }
  };

  const runCheckAll = async () => {
    setCheckingAll(true);
    setSeedMsg("Running parallel checks across all tasks...");
    try {
      const r = await api.checkAll();
      const map: Record<string, "correct" | "partial" | "failed"> = {};
      let okCount = 0;
      for (const q of r.questions) {
        map[q.id] = q.verdict;
        if (q.verdict === "correct") okCount++;
      }
      setCheckAllMap(map);
      setSeedMsg(`Check All: ${okCount}/${r.questions.length} correct (${r.percent}%)`);
    } catch (e: unknown) {
      setSeedMsg(`Check All failed: ${e instanceof Error ? e.message : String(e)}`);
    } finally {
      setCheckingAll(false);
    }
  };

  const toggleBookmark = (bankId: string, qid: string, title: string) => {
    const key = `${bankId}/${qid}`;
    setBookmarks((prev) => {
      const exists = prev.some((b) => b.key === key);
      const next = exists ? prev.filter((b) => b.key !== key) : [{ key, bankId, qid, title }, ...prev];
      try {
        localStorage.setItem("kf.bookmarks", JSON.stringify(next));
      } catch {
        // ignore quota errors
      }
      return next;
    });
  };

  useEffect(() => {
    if (session.state !== "running" || rightTab !== "docs") return;
    api.proxyStats().then(setProxyStats).catch(() => {});
    const t = setInterval(() => api.proxyStats().then(setProxyStats).catch(() => {}), 5000);
    return () => clearInterval(t);
  }, [session.state, rightTab]);

  useEffect(() => {
    if (session.state !== "running" || (rightTab !== "cluster" && rightTab !== "topology")) return;
    loadOverview();
    if (!overviewAuto) return;
    const t = setInterval(loadOverview, 5000);
    return () => clearInterval(t);
  }, [session.state, rightTab, overviewAuto]);

  const startSession = async (mode: "training" | "mastery" | "exam") => {
    if (!selectedBank) return;
    setError("");
    setStarting(true);
    autoEndedRef.current = false;
    try {
      await api.start(selectedBank.id, mode, seed.trim(), pickedDomains, adaptive);
      setActiveQ(0);
      setViewed(new Set());
      setFlagged(new Set());
      setCheckAllMap({});
      setResults(null);
      await refresh();
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setStarting(false);
    }
  };

  const endExam = async () => {
    setConfirmEnd(false);
    setError("");
    try {
      const r = await api.end();
      setResults(r);
      await refresh();
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : String(e));
    }
  };

  const handleImportFile = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    e.target.value = "";
    if (!file) return;
    setError("");
    setImportMsg("");
    try {
      const text = await file.text();
      const parsed = JSON.parse(text);
      if (!Array.isArray(parsed)) {
        throw new Error("Expected a JSON array of attempts");
      }
      const res = await api.importHistory(parsed as Attempt[]);
      setImportMsg(`Imported ${res.added} new attempt${res.added === 1 ? "" : "s"}`);
      await refresh();
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : String(err));
    }
  };

  const backToLobby = async () => {
    await api.reset();
    setResults(null);
    setQDetail(null);
    setScreen("exams");
    await refresh();
  };

  const retryFailed = async (bankId: string, prevSeed: string, failedIds: string[]) => {
    if (!failedIds.length) return;
    setError("");
    setStarting(true);
    autoEndedRef.current = false;
    try {
      await api.reset().catch(() => {});
      await api.start(bankId, "training", "", [], false, {
        questionIds: failedIds,
        retryOfSeed: prevSeed,
      });
      setActiveQ(0);
      setViewed(new Set());
      setFlagged(new Set());
      setCheckAllMap({});
      setResults(null);
      setLiveCheck(null);
      setHint("");
      setSolution("");
      await refresh();
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setStarting(false);
    }
  };

  const toggleFlag = (qid: string) => {
    setFlagged((prev) => {
      const next = new Set(prev);
      if (next.has(qid)) next.delete(qid);
      else next.add(qid);
      if (session.seed) {
        try {
          localStorage.setItem(
            `kf.progress.${session.seed}`,
            JSON.stringify({ viewed: Array.from(viewed), flagged: Array.from(next) })
          );
        } catch {
          // ignore quota errors
        }
      }
      return next;
    });
  };

  const downloadReport = (r: Results) => {
    const lines: string[] = [
      `# kube-forge Exam Report — ${r.certification}`,
      ``,
      `- **Bank:** \`${r.bankId}\``,
      `- **Mode:** ${r.mode}`,
      `- **Seed:** \`${r.seed}\``,
      `- **Result:** ${r.passed ? "PASSED" : "BELOW THRESHOLD"} (${r.percent}%, passing ${r.passingScore}%)`,
      `- **Points:** ${r.earned}/${r.total}${r.pointsPercent !== undefined ? ` (${r.pointsPercent}% unweighted)` : ""}`,
      `- **Elapsed:** ${fmtDuration(r.elapsedSeconds)}`,
      ``,
      `## Domain Breakdown`,
      ``,
      `| Domain | Score | Points | Weight |`,
      `|---|---:|---:|---:|`,
      ...r.domains.map((d) => {
        const p = d.total ? Math.round((d.earned * 100) / d.total) : 0;
        return `| ${d.domain} | ${p}% | ${d.earned}/${d.total} | ${Math.round(d.weightPct)}% |`;
      }),
      ``,
      `## Task Breakdown`,
      ``,
      ...r.questions.flatMap((q) => {
        const head = `### ${q.id}: ${q.title} — ${q.verdict.toUpperCase()} (${q.earned}/${q.total} pts)`;
        const checks = (q.checks || []).map((c) => `- [${c.passed ? "x" : " "}] **${c.desc}**: ${c.message}`);
        return [head, ...checks, ``];
      }),
    ];
    const blob = new Blob([lines.join("\n")], { type: "text/markdown;charset=utf-8" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = `kube-forge-${r.bankId}-${r.seed}.md`;
    a.click();
    URL.revokeObjectURL(url);
  };

  const toggleDomain = (d: string) => {
    setPickedDomains((prev) => (prev.includes(d) ? prev.filter((x) => x !== d) : [...prev, d]));
  };

  const openDocLink = async (url: string) => {
    if (appInfo?.desktopEnabled) {
      setRightTab("desktop");
      try {
        await api.openDoc(url);
        setSeedMsg(`Opened in VNC Firefox: ${url}`);
      } catch (e: unknown) {
        setError(e instanceof Error ? e.message : String(e));
      }
      return;
    }
    window.open(url, "_blank", "noopener,noreferrer");
  };

  const toggleOption = async (idx: number) => {
    if (!qDetail) return;
    const prev = session.answers?.[qDetail.id] || [];
    const next = qDetail.multi
      ? prev.includes(idx)
        ? prev.filter((x) => x !== idx)
        : [...prev, idx].sort((a, b) => a - b)
      : [idx];
    await api.answer(qDetail.id, next);
    setSession((s) => ({ ...s, answers: { ...(s.answers || {}), [qDetail.id]: next } }));
  };

  // Timer computation
  let clockText = "Untimed";
  let timerClass = "timer-readout";
  let remSec: number | null = null;
  if (session.state === "running" && session.durationSeconds > 0 && session.startedAt) {
    const pauseOffset = paused && pausedAtRef.current ? Math.round((Date.now() - pausedAtRef.current) / 1000) : 0;
    const elapsed = Math.max(0, Math.floor((Date.now() - new Date(session.startedAt).getTime()) / 1000) - pausedTotalSec - pauseOffset + tick * 0);
    remSec = Math.max(0, session.durationSeconds - elapsed);
    clockText = paused ? `${fmtClock(remSec)} (paused)` : fmtClock(remSec);
    if (remSec <= 300) timerClass += " danger";
    else if (remSec <= 900) timerClass += " warn";
  }

  useEffect(() => {
    const isExpired = remSec === 0 || Boolean(session.expired);
    if (session.state === "running" && session.durationSeconds > 0 && isExpired && !autoEndedRef.current) {
      autoEndedRef.current = true;
      endExam();
    }
  }, [session.state, session.durationSeconds, remSec, session.expired]);

  // RUNNING: HANDS-ON OR MCQ
  if (session.state === "running") {
    const totalQ = session.questions?.length || 0;
    const viewedCount = session.questions?.filter((q) => viewed.has(q.id)).length || 0;
    const flaggedCount = flagged.size;
    const pct = totalQ ? Math.round((viewedCount * 100) / totalQ) : 0;

    return (
      <div className="exam-layout">
        <header className="timer-bar">
          <div className="row" style={{ gap: "0.75rem" }}>
            <span className="brand-mark">KF</span>
            <strong style={{ fontSize: "0.94rem" }}>{session.bankTitle}</strong>
            {uiSettings.showChips && <span className="pill pill-blue">{session.mode}</span>}
            {uiSettings.showChips && <span className="pill pill-warn">seed: {session.seed}</span>}
            {session.retryOfSeed && (
              <span className="pill pill-green" title={`Retrying failed tasks from seed ${session.retryOfSeed} with fresh namespaces & resource names`}>
                retry · fresh names
              </span>
            )}
          </div>
          <div className="row" style={{ gap: "0.8rem" }}>
            <div className="exam-progress">
              <span>{viewedCount}/{totalQ} viewed{flaggedCount > 0 ? ` · ${flaggedCount} flagged` : ""}</span>
              <div className="exam-progress-track">
                <div className="exam-progress-fill" style={{ width: `${pct}%` }} />
              </div>
            </div>
            <span className={timerClass} role="timer">{clockText}</span>
            {session.durationSeconds > 0 && (
              <button className="btn btn-ghost btn-sm" onClick={togglePause} title="Pause / Resume timer">
                {paused ? "▶" : "⏸"}
              </button>
            )}
            {session.examType === "hands-on" && (
              <button
                className={`btn btn-sm ${diffCount > 0 ? "btn-primary" : "btn-ghost"}`}
                onClick={() => { refreshDiff(); setDiffModalOpen(true); }}
                title="View modified lab files"
              >
                Δ {diffCount} changed
              </button>
            )}
            {session.bankId && (
              <button className="btn btn-ghost btn-sm" onClick={() => openTips(session.bankId!)} title="Exam tips (t)">Tips</button>
            )}
            <button className="btn btn-ghost btn-sm" onClick={() => setPaletteOpen(true)} title="Command palette (Cmd/Ctrl+K)">⌘K</button>
            <button className="btn btn-ghost btn-sm" onClick={() => setSettingsOpen(true)} title="Settings">⚙</button>
            <button className="btn btn-ghost btn-sm" onClick={() => setNotesOpen((v) => !v)} title="Task scratchpad">Notes</button>
            <button className="btn btn-ghost btn-sm" onClick={() => setHelpOpen(true)} title="Shortcuts (?)">?</button>
            <button className="btn btn-ghost btn-sm" onClick={cycleTheme} title="Toggle theme">
              {theme === "dark" ? "☾" : theme === "light" ? "☀" : "◐"}
            </button>
            <button className="btn btn-danger btn-sm" onClick={() => setConfirmEnd(true)}>
              End &amp; Grade
            </button>
          </div>
        </header>

        <UpdateBanner ctrl={ota} />
        {renderGlobalModals()}
        {error && <div className="callout callout-danger" style={{ borderRadius: 0 }}>{error}</div>}
        {remSec !== null && remSec <= 300 && remSec > 0 && (
          <div className="callout callout-warn" style={{ borderRadius: 0, padding: "0.45rem 1rem", fontSize: "0.84rem" }}>
            <strong>5 minutes or less remaining ({clockText})</strong> — this attempt will automatically end and grade at 0:00.
          </div>
        )}

        {session.examType === "hands-on" ? (
          <div className="exam-body">
            <aside className="question-pane" style={{ width: paneWidth }}>
              <div className="q-strip">
                {session.questions?.map((q, i) => {
                  const verdict = checkAllMap[q.id];
                  const cls = [
                    "q-num",
                    i === activeQ ? "active" : "",
                    viewed.has(q.id) ? "viewed" : "",
                    flagged.has(q.id) ? "flagged" : "",
                  ].join(" ");
                  const style = verdict === "correct"
                    ? { borderColor: "var(--success)", color: "var(--success)" }
                    : verdict === "partial"
                      ? { borderColor: "var(--warning)", color: "var(--warning)" }
                      : verdict === "failed"
                        ? { borderColor: "var(--danger)", color: "var(--danger)" }
                        : undefined;
                  return (
                    <button key={q.id} className={cls} style={style} onClick={() => setActiveQ(i)}>
                      {i + 1}
                    </button>
                  );
                })}
                <div className="spacer" />
                {currentMeta && session.bankId && (
                  <button
                    className={`btn btn-sm ${bookmarks.some((b) => b.key === `${session.bankId}/${currentMeta.id}`) ? "btn-primary" : ""}`}
                    onClick={() => toggleBookmark(session.bankId!, currentMeta.id, currentMeta.title)}
                    title="Bookmark task across sessions"
                  >
                    {bookmarks.some((b) => b.key === `${session.bankId}/${currentMeta.id}`) ? "🔖 Saved" : "🔖 Save"}
                  </button>
                )}
                {currentMeta && (
                  <button
                    className={`btn btn-sm ${flagged.has(currentMeta.id) ? "btn-warn" : ""}`}
                    onClick={() => toggleFlag(currentMeta.id)}
                  >
                    {flagged.has(currentMeta.id) ? "★ Flagged" : "☆ Flag"}
                  </button>
                )}
                {currentMeta && (
                  <button
                    className="btn btn-sm"
                    title="Report a bug or problem with this lab on GitHub"
                    onClick={() => setReportOpen(true)}
                  >
                    ⚑ Report Issue
                  </button>
                )}
              </div>

              {qDetail && (
                <div className="q-scroll">
                  <div>
                    <div className="row">
                      <span className="pill pill-blue">{qDetail.domain}</span>
                      <span className="pill">{qDetail.weight} pts</span>
                      {currentMeta?.targetSeconds ? (
                        <span className="pill pill-teal">~{Math.max(1, Math.round(currentMeta.targetSeconds / 60))}m target</span>
                      ) : null}
                    </div>
                    <h2 className="q-title">{qDetail.title}</h2>
                  </div>

                  {qDetail.params && Object.keys(qDetail.params).length > 0 && (
                    <div className="params-strip" style={{ alignItems: "center" }}>
                      <span><strong>Seeded:</strong></span>
                      {Object.entries(qDetail.params).map(([k, v]) => (
                        <span key={k}>{k}=<strong>{v}</strong></span>
                      ))}
                      <button
                        type="button"
                        className="copy-btn"
                        style={{ marginLeft: "auto", color: "inherit", borderColor: "currentColor" }}
                        onClick={() => {
                          const exports = Object.entries(qDetail.params || {}).map(([k, v]) => `export ${k}="${v}"`).join("; ");
                          navigator.clipboard?.writeText(exports);
                          setSeedMsg("Copied shell exports to clipboard");
                        }}
                      >
                        Copy exports
                      </button>
                    </div>
                  )}

                  {notesOpen && currentMeta && (
                    <div className="callout">
                      <div className="row" style={{ marginBottom: "0.35rem" }}>
                        <strong style={{ fontSize: "0.8rem" }}>Scratchpad ({currentMeta.id})</strong>
                        <span className="muted" style={{ fontSize: "0.74rem" }}>saved locally</span>
                      </div>
                      <textarea
                        value={noteText}
                        onChange={(e) => {
                          setNoteText(e.target.value);
                          localStorage.setItem(`kf.note.${session.seed}.${currentMeta.id}`, e.target.value);
                        }}
                        placeholder="Jot IPs, pod names, or YAML drafts..."
                        rows={3}
                        className="input"
                        style={{ width: "100%", resize: "vertical" }}
                      />
                    </div>
                  )}

                  <Markdown content={qDetail.markdown} />

                  {uiSettings.showInspector && session.examType === "hands-on" && (() => {
                    const paths = Array.from(new Set(qDetail.markdown.match(/\/opt\/course\/[A-Za-z0-9_.\-/]+/g) || []));
                    if (paths.length === 0) return null;
                    return (
                      <div style={{ display: "flex", flexWrap: "wrap", gap: 6, marginTop: "0.45rem", alignItems: "center" }}>
                        <span style={{ fontSize: "0.74rem", opacity: 0.7 }}>Staged files:</span>
                        {paths.map((fp) => (
                          <button
                            key={fp}
                            type="button"
                            className="btn btn-sm"
                            style={{ fontFamily: "monospace", fontSize: "0.75rem", padding: "2px 8px" }}
                            onClick={() => { setEditorPath(fp); setEditorOpen(true); }}
                          >
                            {fp.split("/").pop()} ↗
                          </button>
                        ))}
                      </div>
                    );
                  })()}

                  {uiSettings.showDocs && qDetail.docs && qDetail.docs.length > 0 && (
                    <div className="docs-list">
                      {qDetail.docs.map((d) => (
                        <button
                          key={d.url}
                          type="button"
                          className="docs-link"
                          style={{ cursor: "pointer" }}
                          onClick={() => openDocLink(d.url)}
                        >
                          {d.label} {appInfo?.desktopEnabled ? "→ Firefox" : "↗"}
                        </button>
                      ))}
                    </div>
                  )}

                  {session.helpAllowed && (
                    <div className="row" style={{ paddingTop: "0.4rem", flexWrap: "wrap", gap: "0.4rem" }}>
                      {uiSettings.showHints && currentMeta && currentMeta.hintCount > 0 && (
                        <button
                          className="btn btn-sm"
                          onClick={() => {
                            const nextTier = Math.min(currentMeta.hintCount, hintTier + 1);
                            api.hint(qDetail.id, nextTier).then((h) => {
                              setHintTier(nextTier);
                              setHint(h.markdown);
                            });
                          }}
                        >
                          {hintTier > 0 && hintTier < currentMeta.hintCount
                            ? `Next Hint (${hintTier}/${currentMeta.hintCount})`
                            : hintTier >= currentMeta.hintCount
                              ? `Hint (${currentMeta.hintCount}/${currentMeta.hintCount})`
                              : `Hint (1/${currentMeta.hintCount})`}
                        </button>
                      )}
                      {uiSettings.showSolution && (
                        <button className="btn btn-sm" onClick={() => api.solution(qDetail.id).then((s) => setSolution(s.markdown))}>
                          Solution
                        </button>
                      )}
                      {uiSettings.showInspector && session.examType === "hands-on" && extractQuestionFiles(qDetail?.markdown).length > 0 && (
                        <button className="btn btn-sm" onClick={openFirstStagedFile}>
                          Inspect File{extractQuestionFiles(qDetail?.markdown).length > 1 ? ` (${extractQuestionFiles(qDetail?.markdown).length})` : ""}
                        </button>
                      )}
                      {uiSettings.showVerify && (
                        <>
                          <button className="btn btn-primary btn-sm" onClick={() => api.checkOne(qDetail.id).then((r) => { setLiveCheck(r); setCheckAllMap((m) => ({ ...m, [qDetail.id]: r.verdict })); refreshDiff(); })}>
                            Check Task
                          </button>
                          <button className="btn btn-sm" disabled={checkingAll} onClick={runCheckAll}>
                            {checkingAll ? "Checking..." : "Check All"}
                          </button>
                        </>
                      )}
                      {uiSettings.showReset && appInfo?.clusterReady && session.examType === "hands-on" && (
                        <button
                          className="btn btn-sm"
                          onClick={() => {
                            setSeedMsg(`Resetting ${qDetail.id}...`);
                            setLiveCheck(null);
                            api.resetOne(qDetail.id)
                              .then((r) => {
                                const ok = r.seeded?.every((x) => x.ok) ?? true;
                                setSeedMsg(ok ? `Task ${qDetail.id} re-seeded cleanly` : `Task ${qDetail.id} reset reported an error`);
                                refreshDiff();
                                if (rightTab === "cluster") loadOverview();
                                if (uiSettings.autoRecheckAfterReset) {
                                  api.checkOne(qDetail.id).then((cr) => { setLiveCheck(cr); setCheckAllMap((m) => ({ ...m, [qDetail.id]: cr.verdict })); }).catch(() => {});
                                }
                              })
                              .catch((e) => setSeedMsg(`Reset failed: ${e.message}`));
                          }}
                        >
                          Reset Task
                        </button>
                      )}
                    </div>
                  )}

                  {hint && (
                    <div className="callout callout-warn">
                      <strong>Hint</strong>
                      <Markdown content={hint} />
                    </div>
                  )}
                  {solution && (
                    <div className="callout callout-success">
                      <strong>Reference Solution</strong>
                      <Markdown content={solution} />
                    </div>
                  )}
                  {liveCheck && (
                    <div className={`callout ${liveCheck.verdict === "correct" ? "callout-success" : "callout-warn"}`}>
                      <strong>{liveCheck.verdict.toUpperCase()} — {liveCheck.earned}/{liveCheck.total} pts</strong>
                      {liveCheck.checks?.map((c) => (
                        <div key={c.id} className={`check-row ${c.passed ? "check-pass" : "check-fail"}`}>
                          <span>{c.passed ? "✓" : "✗"}</span>
                          <span><strong>{c.desc}:</strong> {c.message}</span>
                        </div>
                      ))}
                    </div>
                  )}
                </div>
              )}
            </aside>
            <div
              className="resizer"
              role="separator"
              aria-orientation="vertical"
              aria-label="Resize task and terminal panes"
              onMouseDown={() => {
                dragging.current = true;
                document.body.style.cursor = "col-resize";
              }}
            />
            <section className="terminal-pane" style={{ display: "flex", flexDirection: "column" }}>
              <div className="terminal-chrome" style={{ gap: "0.4rem" }}>
                <div className="row" style={{ gap: "0.3rem" }}>
                  {isWasmMode() ? (
                    <button
                      className={`btn btn-sm ${rightTab === "tabernetes" ? "btn-primary" : "btn-ghost"}`}
                      style={{ padding: "0.2rem 0.55rem", fontSize: "0.75rem" }}
                      onClick={() => setRightTab("tabernetes")}
                    >
                      Terminal (Real K8s)
                    </button>
                  ) : (
                    <button
                      className={`btn btn-sm ${rightTab === "terminal" ? "btn-primary" : "btn-ghost"}`}
                      style={{ padding: "0.2rem 0.55rem", fontSize: "0.75rem" }}
                      onClick={() => setRightTab("terminal")}
                    >
                      Terminal (xterm.js)
                    </button>
                  )}
                  {!isWasmMode() && (
                    <button
                      className={`btn btn-sm ${rightTab === "desktop" ? "btn-primary" : "btn-ghost"}`}
                      style={{ padding: "0.2rem 0.55rem", fontSize: "0.75rem" }}
                      onClick={() => setRightTab("desktop")}
                    >
                      Desktop + Firefox (noVNC)
                    </button>
                  )}
                  <button
                    className={`btn btn-sm ${rightTab === "docs" ? "btn-primary" : "btn-ghost"}`}
                    style={{ padding: "0.2rem 0.55rem", fontSize: "0.75rem" }}
                    onClick={() => setRightTab("docs")}
                  >
                    Docs &amp; Proxy
                  </button>
                  <button
                    className={`btn btn-sm ${rightTab === "cluster" ? "btn-primary" : "btn-ghost"}`}
                    style={{ padding: "0.2rem 0.55rem", fontSize: "0.75rem" }}
                    onClick={() => setRightTab("cluster")}
                  >
                    Cluster
                  </button>
                  <button
                    className={`btn btn-sm ${rightTab === "topology" ? "btn-primary" : "btn-ghost"}`}
                    style={{ padding: "0.2rem 0.55rem", fontSize: "0.75rem" }}
                    onClick={() => setRightTab("topology")}
                  >
                    Topology &amp; Chaos
                  </button>
                </div>
                <div className="row" style={{ gap: "0.4rem" }}>
                  {appInfo?.clusterReady && (
                    <>
                      <button
                        className="btn btn-sm"
                        style={{ padding: "0.2rem 0.5rem", fontSize: "0.72rem" }}
                        onClick={() => {
                          setSeedMsg("Seeding...");
                          api.seedLab()
                            .then((r) => {
                              setSeedMsg(`Seeded ${r.seeded.filter((x) => x.ok).length}/${r.seeded.length} scenarios`);
                              if (rightTab === "cluster") loadOverview();
                            })
                            .catch((e) => setSeedMsg(`Seed failed: ${e.message}`));
                        }}
                      >
                        Seed Lab
                      </button>
                      <button
                        className="btn btn-sm"
                        style={{ padding: "0.2rem 0.5rem", fontSize: "0.72rem" }}
                        onClick={() => {
                          setSeedMsg("Resetting lab namespaces...");
                          api.resetLab()
                            .then((r) => {
                              setSeedMsg(`Reset & re-seeded ${r.seeded.filter((x) => x.ok).length}/${r.seeded.length} scenarios`);
                              if (rightTab === "cluster") loadOverview();
                            })
                            .catch((e) => setSeedMsg(`Reset failed: ${e.message}`));
                        }}
                      >
                        Reset Lab
                      </button>
                    </>
                  )}
                  <span style={{ fontSize: "0.72rem", color: appInfo?.clusterReady ? "#63d68a" : "#e8c46a" }}>
                    {isWasmMode()
                      ? appInfo?.profile === "tabernetes-wasm"
                        ? "● Tabernetes live"
                        : "● WASM ready"
                      : appInfo?.clusterReady
                      ? "● k3s live"
                      : "○ local mode"}
                  </span>
                </div>
              </div>
              {seedMsg && (
                <div style={{ padding: "0.3rem 0.85rem", fontSize: "0.76rem", background: "#1b2a4c", color: "#a8c4fc" }}>
                  {seedMsg}
                </div>
              )}
              {isWasmMode() && (
                <div style={{ flex: 1, display: rightTab === "tabernetes" ? "flex" : "none", flexDirection: "column", minHeight: 0 }}>
                  <Suspense fallback={<div style={{ padding: 16, opacity: 0.75 }}>Loading Tabernetes WASM tools…</div>}>
                  <TabernetesPane
                    onReady={() => {
                      // Auto-clean stale namespaces from previous visits & seed the active question into real Tabernetes kube-apiserver once booted
                      const curQ = session.questions?.[activeQ];
                      if (curQ && session.examType === "hands-on") {
                        setSeedMsg(`Cleaning stale namespaces & seeding ${curQ.id} into real kube-apiserver…`);
                        api.focus(curQ.id)
                          .then(() => setSeedMsg(`Tabernetes ready — ${curQ.id} files & live resources seeded`))
                          .catch((err) => setSeedMsg(`Tabernetes seed warning for ${curQ.id}: ${err instanceof Error ? err.message : String(err)}`));
                      }
                      api.info().then(setAppInfo).catch(() => {});
                    }}
                  />
                  </Suspense>
                </div>
              )}
              {!isWasmMode() && rightTab === "terminal" && <TerminalPane />}
              {rightTab === "desktop" && (
                appInfo?.desktopEnabled ? (
                  <iframe
                    src="/desktop/vnc.html?autoconnect=1&resize=scale"
                    title="kube-forge Linux desktop with restricted Firefox browser"
                    style={{ flex: 1, width: "100%", border: 0, background: "#0b0f16" }}
                  />
                ) : (
                  <div style={{ flex: 1, display: "flex", alignItems: "center", justifyContent: "center", padding: "2rem", color: "#c3ccd9" }}>
                    <div style={{ maxWidth: 460, textAlign: "center", lineHeight: 1.6 }}>
                      <h3 style={{ marginTop: 0, color: "#fff" }}>
                        {isWasmMode() ? "In-Browser WASM Sandbox & Real Control Plane Demos" : "Full Linux Desktop + Restricted Firefox"}
                      </h3>
                      {isWasmMode() ? (
                        <>
                          <p>
                            You are running the <strong>NIGHTLY pure-browser WASM</strong> build — all <strong>243 questions</strong> (163 hands-on labs + 80 MCQs) execute locally in your browser with zero server or Docker required.
                          </p>
                          <p style={{ fontSize: "0.88rem", color: "#9aa7ba" }}>
                            Want a real upstream Kubernetes control plane or Linux kernel in WASM? Explore these experimental demos alongside kube-forge:
                          </p>
                          <div style={{ display: "flex", gap: "0.6rem", justifyContent: "center", flexWrap: "wrap", margin: "0.9rem 0" }}>
                            <a className="btn btn-primary btn-sm" href="https://jkroepke.de/tabernetes/" target="_blank" rel="noreferrer">
                              Tabernetes (K8s WASM) ↗
                            </a>
                            <a className="btn btn-ghost btn-sm" href="https://unkernel.dev/" target="_blank" rel="noreferrer">
                              Unkernel (Linux WASM) ↗
                            </a>
                          </div>
                        </>
                      ) : (
                        <>
                          <p>
                            Start the full containerized stack (<code>k3s</code> + <code>kf-proxy</code> + <code>kf-desktop</code> + <code>kf-server</code>) to unlock the live XFCE4 desktop, terminal, and allowlisted Firefox docs browser right inside this pane:
                          </p>
                          <pre style={{ background: "#161d2b", padding: "0.75rem", borderRadius: 8, textAlign: "left", overflowX: "auto" }}>
{`cd kube-forge
./kf up`}
                          </pre>
                        </>
                      )}
                    </div>
                  </div>
                )
              )}
              {rightTab === "docs" && (
                <div style={{ flex: 1, overflowY: "auto", padding: "1.25rem", color: "#dfe5ee" }}>
                  <h3 style={{ marginTop: 0 }}>Allowlisted Documentation &amp; Proxy Policy</h3>
                  <p style={{ fontSize: "0.86rem", color: "#9aa7ba" }}>
                    Inside the <code>kf-desktop</code> Firefox browser, traffic routes through <code>kf-proxy:3128</code> with both allowlists and deny-overrides enabled.
                  </p>
                  <div style={{ display: "flex", flexDirection: "column", gap: "0.5rem", marginTop: "0.75rem" }}>
                    {[
                      ["Kubernetes Documentation", "https://kubernetes.io/docs/"],
                      ["Gateway API Reference", "https://gateway-api.sigs.k8s.io/"],
                      ["Helm Docs", "https://helm.sh/docs/"],
                      ["Falco Runtime Security", "https://falco.org/docs/"],
                      ["Trivy Scanner Docs", "https://aquasecurity.github.io/trivy/"],
                    ].map(([label, url]) => (
                      <button
                        key={url}
                        type="button"
                        className="docs-link"
                        style={{ padding: "0.55rem 0.8rem", justifyContent: "space-between", cursor: "pointer", width: "100%" }}
                        onClick={() => openDocLink(url)}
                      >
                        <span>{label}</span>
                        <span>{appInfo?.desktopEnabled ? "Open in VNC Firefox →" : "↗"}</span>
                      </button>
                    ))}
                  </div>
                  <div className="callout callout-danger" style={{ marginTop: "1rem", color: "#fca5a5" }}>
                    <strong>Blocked by kf-proxy deny-override:</strong> <code>discuss.kubernetes.io</code>, <code>slack.k8s.io</code>, <code>kubernetes.io/blog/*</code>, <code>stackoverflow.com</code>.
                  </div>
                  <div className="callout" style={{ marginTop: "1rem" }}>
                    <div className="row" style={{ marginBottom: "0.35rem" }}>
                      <strong style={{ fontSize: "0.82rem" }}>Exam Terminal Speed Setup</strong>
                      <span className="spacer" />
                      <button
                        type="button"
                        className="btn btn-sm"
                        style={{ padding: "0.18rem 0.5rem", fontSize: "0.72rem" }}
                        onClick={() => {
                          const cmd = `alias k=kubectl\nexport do="--dry-run=client -o yaml"\nexport now="--force --grace-period=0"`;
                          navigator.clipboard?.writeText(cmd);
                          setSeedMsg("Copied kubectl speed aliases to clipboard");
                        }}
                      >
                        Copy snippet
                      </button>
                    </div>
                    <pre style={{ margin: 0, fontSize: "0.78rem", background: "#0b1120", padding: "0.55rem 0.7rem", borderRadius: 6, overflowX: "auto" }}>
{`alias k=kubectl
export do="--dry-run=client -o yaml"
export now="--force --grace-period=0"`}
                    </pre>
                  </div>
                  {labHealth && (
                    <div className="row" style={{ marginTop: "1rem", flexWrap: "wrap" }}>
                      <span className={`pill ${labHealth.clusterReady ? "pill-green" : "pill-danger"}`}>k3s: {labHealth.clusterReady ? "ready" : "down"}</span>
                      <span className={`pill ${labHealth.gatewayCRDs >= 5 ? "pill-green" : "pill-warn"}`}>Gateway CRDs: {labHealth.gatewayCRDs}</span>
                      <span className={`pill ${labHealth.desktopReady ? "pill-green" : "pill-warn"}`}>noVNC: {labHealth.desktopReady ? "ready" : "off"}</span>
                      <span className={`pill ${labHealth.openerReady ? "pill-green" : "pill-warn"}`}>Firefox opener: {labHealth.openerReady ? "ready" : "off"}</span>
                    </div>
                  )}
                  {proxyStats?.available && (
                    <div className="callout" style={{ marginTop: "1rem" }}>
                      <div className="row" style={{ marginBottom: "0.45rem" }}>
                        <strong style={{ fontSize: "0.82rem" }}>Live Proxy Audit Feed</strong>
                        <span className="pill pill-green">{proxyStats.allowed} allowed</span>
                        <span className={`pill ${proxyStats.blocked > 0 ? "pill-danger" : "pill"}`}>{proxyStats.blocked} blocked</span>
                      </div>
                      {proxyStats.recent.length === 0 ? (
                        <div className="muted" style={{ fontSize: "0.78rem" }}>No browser traffic routed through kf-proxy yet.</div>
                      ) : (
                        <div style={{ display: "flex", flexDirection: "column", gap: "0.25rem", maxHeight: 150, overflowY: "auto", fontSize: "0.75rem", fontFamily: "ui-monospace, SFMono-Regular, Menlo, monospace" }}>
                          {proxyStats.recent.slice(0, 12).map((ev, i) => (
                            <div key={`${ev.time}-${i}`} style={{ color: ev.allowed ? "#6ee7b7" : "#fca5a5" }}>
                              {ev.allowed ? "ALLOW" : "BLOCK"} {ev.method} {ev.host}{ev.path || ""}
                            </div>
                          ))}
                        </div>
                      )}
                    </div>
                  )}
                </div>
              )}
              {rightTab === "topology" && qDetail && (
                <LabTopologyStudio
                  qDetail={qDetail}
                  liveCheck={liveCheck}
                  overview={overview}
                  stagedFiles={extractQuestionFiles(qDetail?.markdown)}
                  onOpenFile={(fp) => { setEditorPath(fp); setEditorOpen(true); }}
                  onRefreshCluster={loadOverview}
                  onCheckTask={() => {
                    api.checkOne(qDetail.id)
                      .then((r) => { setLiveCheck(r); setCheckAllMap((m) => ({ ...m, [qDetail.id]: r.verdict })); refreshDiff(); })
                      .catch(() => {});
                  }}
                />
              )}
              {rightTab === "cluster" && (() => {
                const nsList = overview
                  ? Array.from(new Set([
                      ...overview.pods.map((p) => p.namespace),
                      ...overview.services.map((s) => s.namespace),
                      ...(overview.pvcs || []).map((p) => p.namespace),
                      ...overview.events.map((e) => e.namespace),
                    ])).sort()
                  : [];
                const activeNS = overviewNS !== "all" && !nsList.includes(overviewNS) ? "all" : overviewNS;
                const qTerm = overviewSearch.trim().toLowerCase();
                const pods = overview
                  ? overview.pods.filter((p) => (activeNS === "all" || p.namespace === activeNS) && (!qTerm || `${p.namespace}/${p.name} ${p.status}`.toLowerCase().includes(qTerm)))
                  : [];
                const services = overview
                  ? overview.services.filter((s) => (activeNS === "all" || s.namespace === activeNS) && (!qTerm || `${s.namespace}/${s.name}`.toLowerCase().includes(qTerm)))
                  : [];
                const pvcs = overview
                  ? (overview.pvcs || []).filter((p) => (activeNS === "all" || p.namespace === activeNS) && (!qTerm || `${p.namespace}/${p.name} ${p.status}`.toLowerCase().includes(qTerm)))
                  : [];
                const events = overview ? (activeNS === "all" ? overview.events : overview.events.filter((e) => e.namespace === activeNS)) : [];
                return (
                <div style={{ flex: 1, overflowY: "auto", padding: "1.25rem", color: "#dfe5ee" }}>
                  <div className="row" style={{ marginBottom: "0.85rem", flexWrap: "wrap", gap: "0.5rem" }}>
                    <h3 style={{ margin: 0 }}>Live Lab Cluster Overview</h3>
                    <span className="pill" style={{ background: "#1b2434", color: "#cbd5e1", borderColor: "#2c3a52" }}>non-system only</span>
                    <span className="spacer" />
                    <input
                      type="text"
                      className="input"
                      placeholder="Filter pods/services..."
                      value={overviewSearch}
                      onChange={(e) => setOverviewSearch(e.target.value)}
                      style={{ padding: "0.2rem 0.5rem", fontSize: "0.75rem", width: 155 }}
                    />
                    {nsList.length > 0 && (
                      <select
                        className="input"
                        style={{ padding: "0.2rem 0.45rem", fontSize: "0.75rem", width: "auto" }}
                        value={activeNS}
                        onChange={(e) => setOverviewNS(e.target.value)}
                        aria-label="Filter by namespace"
                      >
                        <option value="all">All namespaces ({nsList.length})</option>
                        {nsList.map((ns) => (
                          <option key={ns} value={ns}>{ns}</option>
                        ))}
                      </select>
                    )}
                    <label className="row" style={{ fontSize: "0.76rem", color: "#9aa7ba", cursor: "pointer", gap: "0.3rem" }}>
                      <input type="checkbox" checked={overviewAuto} onChange={(e) => setOverviewAuto(e.target.checked)} />
                      <span>Auto (5s)</span>
                    </label>
                    <button className="btn btn-sm" onClick={loadOverview} disabled={overviewLoading}>
                      {overviewLoading ? "Refreshing..." : "Refresh"}
                    </button>
                  </div>

                  {!overview || !overview.ready ? (
                    <p style={{ color: "#9aa7ba", fontSize: "0.88rem" }}>
                      {overviewLoading ? "Querying k3s cluster..." : "Cluster is not reachable right now. Start k3s to inspect live scenario resources."}
                    </p>
                  ) : (
                    <div style={{ display: "flex", flexDirection: "column", gap: "1.2rem" }}>
                      <div className="row" style={{ flexWrap: "wrap" }}>
                        <span className="pill pill-blue">{pods.length} pod{pods.length === 1 ? "" : "s"}</span>
                        <span className="pill pill-teal">{services.length} service{services.length === 1 ? "" : "s"}</span>
                        <span className={`pill ${events.length > 0 ? "pill-warn" : "pill-green"}`}>
                          {events.length} warning{events.length === 1 ? "" : "s"}
                        </span>
                        {nodesInfo?.nodes.map((n) => (
                          <span key={n.name} className={`pill ${n.status === "Ready" ? "pill-green" : "pill-danger"}`}>
                            node: {n.name} ({n.version}, {n.cpu} cpu)
                          </span>
                        ))}
                      </div>

                      {isWasmMode() && hasRegistryMirror() && (
                        <div className="row" style={{ fontSize: "0.78rem", gap: "0.5rem", flexWrap: "wrap" }}>
                          <span className="pill pill-green">CORS registry mirror active</span>
                          <button
                            className="btn btn-sm"
                            style={{ padding: "0.15rem 0.45rem", fontSize: "0.72rem" }}
                            onClick={() => {
                              const cur = localStorage.getItem("kf.tabernetes.registry") || "";
                              const next = window.prompt("Optional custom Docker Hub CORS pull-through mirror URL (leave blank to use default Cloudflare mirror):", cur);
                              if (next === null) return;
                              if (next.trim()) localStorage.setItem("kf.tabernetes.registry", next.trim());
                              else localStorage.removeItem("kf.tabernetes.registry");
                              window.location.reload();
                            }}
                          >
                            Change Mirror
                          </button>
                        </div>
                      )}

                      {isWasmMode() && !hasRegistryMirror() && events.some((e) => e.message.includes("no registry mirror") || e.message.includes("CORS")) && (
                        <div className="callout callout-info" style={{ background: "#10203a", borderColor: "#2563eb", color: "#dbeafe", margin: 0, fontSize: "0.8rem", lineHeight: 1.45 }}>
                          <strong>Browser WASM Note (No CORS Registry Mirror):</strong> Tabernetes runs a real upstream Kubernetes control plane (<code>kube-apiserver</code>, <code>kube-scheduler</code>, <code>kubectl</code>) in your tab, so all API/RBAC/NetworkPolicy/Service/CRD labs work natively. However, Docker Hub sends no CORS headers, so static GitHub Pages cannot pull <code>nginx</code>/<code>busybox</code> images directly — causing the <code>ErrImagePull</code> warnings below.
                          <div className="row" style={{ gap: "0.45rem", marginTop: "0.5rem", flexWrap: "wrap" }}>
                            <button
                              className="btn btn-sm"
                              style={{ background: "#1e3a5f", color: "#fff", border: "1px solid #3b82f6" }}
                              onClick={() => {
                                const cur = localStorage.getItem("kf.tabernetes.registry") || "";
                                const next = window.prompt("Optional Docker Hub CORS pull-through mirror URL (leave blank to clear):", cur);
                                if (next === null) return;
                                if (next.trim()) localStorage.setItem("kf.tabernetes.registry", next.trim());
                                else localStorage.removeItem("kf.tabernetes.registry");
                                window.location.reload();
                              }}
                            >
                              Set Registry Mirror
                            </button>
                            <span style={{ color: "#93c5fd" }}>
                              Or run <code>kube-forge up</code> locally for real <code>k3s</code> containers.
                            </span>
                          </div>
                        </div>
                      )}

                      {podLog && (
                        <div className="callout" style={{ background: "#0b1120", borderColor: "#1e3a5f", margin: 0 }}>
                          <div className="row" style={{ marginBottom: "0.4rem" }}>
                            <strong style={{ fontSize: "0.8rem" }}>Logs: <code>{podLog.ns}/{podLog.pod}</code></strong>
                            <span className="spacer" />
                            <button className="btn btn-sm" style={{ padding: "0.12rem 0.45rem", fontSize: "0.7rem" }} disabled={podLogLoading} onClick={() => openPodLogs(podLog.ns, podLog.pod)}>
                              {podLogLoading ? "..." : "Refresh"}
                            </button>
                            <button className="btn btn-sm" style={{ padding: "0.12rem 0.45rem", fontSize: "0.7rem" }} onClick={() => setPodLog(null)}>
                              Close
                            </button>
                          </div>
                          <pre style={{ margin: 0, maxHeight: 190, overflowY: "auto", fontSize: "0.72rem", whiteSpace: "pre-wrap", color: "#cbd5e1" }}>
                            {podLog.logs || "(no logs yet)"}
                          </pre>
                        </div>
                      )}

                      <div>
                        <h4 style={{ margin: "0 0 0.5rem", fontSize: "0.84rem", textTransform: "uppercase", letterSpacing: "0.05em", color: "#9aa7ba" }}>Pods</h4>
                        {pods.length === 0 ? (
                          <p style={{ color: "#9aa7ba", fontSize: "0.84rem", margin: 0 }}>No non-system pods running yet.</p>
                        ) : (
                          <table>
                            <thead>
                              <tr><th>Namespace</th><th>Name</th><th>Ready</th><th>Status</th><th>Actions</th></tr>
                            </thead>
                            <tbody>
                              {pods.map((p) => {
                                const bad = /CrashLoop|ErrImage|ImagePull|Error|Failed|OOMKilled/i.test(p.status);
                                const good = p.status === "Running" || p.status === "Succeeded" || p.status === "Completed";
                                const pillCls = bad ? "pill-danger" : good ? "pill-green" : "pill-warn";
                                return (
                                  <tr key={`${p.namespace}/${p.name}`}>
                                    <td><code>{p.namespace}</code></td>
                                    <td><code>{p.name}</code></td>
                                    <td>{p.ready}</td>
                                    <td><span className={`pill ${pillCls}`}>{p.status}</span></td>
                                    <td>
                                      <div className="row" style={{ gap: "0.25rem" }}>
                                        <button className="btn btn-sm" style={{ padding: "0.12rem 0.4rem", fontSize: "0.7rem" }} onClick={() => openPodLogs(p.namespace, p.name)}>
                                          Logs
                                        </button>
                                        <button
                                          className="btn btn-sm"
                                          style={{ padding: "0.12rem 0.4rem", fontSize: "0.7rem" }}
                                          title="Copy kubectl describe command"
                                          onClick={() => {
                                            navigator.clipboard?.writeText(`kubectl describe pod ${p.name} -n ${p.namespace}`);
                                            setSeedMsg(`Copied: kubectl describe pod ${p.name} -n ${p.namespace}`);
                                          }}
                                        >
                                          Cmd
                                        </button>
                                      </div>
                                    </td>
                                  </tr>
                                );
                              })}
                            </tbody>
                          </table>
                        )}
                      </div>

                      <div>
                        <h4 style={{ margin: "0 0 0.5rem", fontSize: "0.84rem", textTransform: "uppercase", letterSpacing: "0.05em", color: "#9aa7ba" }}>Services</h4>
                        {services.length === 0 ? (
                          <p style={{ color: "#9aa7ba", fontSize: "0.84rem", margin: 0 }}>No non-system services present.</p>
                        ) : (
                          <table>
                            <thead>
                              <tr><th>Namespace</th><th>Name</th><th>Type</th><th>ClusterIP</th><th>Ports</th></tr>
                            </thead>
                            <tbody>
                              {services.map((svc) => (
                                <tr key={`${svc.namespace}/${svc.name}`}>
                                  <td><code>{svc.namespace}</code></td>
                                  <td><code>{svc.name}</code></td>
                                  <td>{svc.type}</td>
                                  <td><code>{svc.clusterIP}</code></td>
                                  <td>{svc.ports || "—"}</td>
                                </tr>
                              ))}
                            </tbody>
                          </table>
                        )}
                      </div>

                      <div>
                        <h4 style={{ margin: "0 0 0.5rem", fontSize: "0.84rem", textTransform: "uppercase", letterSpacing: "0.05em", color: "#9aa7ba" }}>PersistentVolumeClaims</h4>
                        {pvcs.length === 0 ? (
                          <p style={{ color: "#9aa7ba", fontSize: "0.84rem", margin: 0 }}>No persistent volume claims present.</p>
                        ) : (
                          <table>
                            <thead><tr><th>Namespace</th><th>Name</th><th>Status</th><th>Request</th><th>Capacity</th><th>Access</th></tr></thead>
                            <tbody>{pvcs.map((pvc) => (
                              <tr key={`${pvc.namespace}/${pvc.name}`}>
                                <td><code>{pvc.namespace}</code></td><td><code>{pvc.name}</code></td><td>{pvc.status}</td>
                                <td><code>{pvc.request || "—"}</code></td><td><code>{pvc.capacity || "—"}</code></td><td>{pvc.accessModes || "—"}</td>
                              </tr>
                            ))}</tbody>
                          </table>
                        )}
                      </div>

                      <div>
                        <h4 style={{ margin: "0 0 0.5rem", fontSize: "0.84rem", textTransform: "uppercase", letterSpacing: "0.05em", color: "#9aa7ba" }}>Warning Events</h4>
                        {events.length === 0 ? (
                          <p style={{ color: "#9aa7ba", fontSize: "0.84rem", margin: 0 }}>No warning events in lab namespaces.</p>
                        ) : (
                          <div style={{ display: "flex", flexDirection: "column", gap: "0.45rem" }}>
                            {events.map((ev, i) => (
                              <div key={`${ev.namespace}-${ev.object}-${i}`} className="callout callout-warn" style={{ fontSize: "0.8rem", padding: "0.5rem 0.7rem" }}>
                                <strong>[{ev.namespace}] {ev.reason}</strong> · <code>{ev.object}</code>
                                <div style={{ marginTop: "0.2rem" }}>{ev.message}</div>
                              </div>
                            ))}
                          </div>
                        )}
                      </div>
                    </div>
                  )}
                </div>
                );
              })()}
            </section>
          </div>
        ) : (
          <div className="mcq-container">
            <div className="q-strip" style={{ borderRadius: "var(--radius-l)", border: "1px solid var(--border)", marginBottom: "1rem" }}>
              {session.questions?.map((q, i) => {
                const answered = (session.answers?.[q.id] || []).length > 0;
                const cls = [
                  "q-num",
                  i === activeQ ? "active" : "",
                  answered ? "answered" : "",
                  flagged.has(q.id) ? "flagged" : "",
                ].join(" ");
                return (
                  <button key={q.id} className={cls} onClick={() => setActiveQ(i)}>
                    {i + 1}
                  </button>
                );
              })}
              <div className="spacer" />
              {currentMeta && (
                <button
                  className={`btn btn-sm ${flagged.has(currentMeta.id) ? "btn-warn" : ""}`}
                  onClick={() => toggleFlag(currentMeta.id)}
                >
                  {flagged.has(currentMeta.id) ? "★ Flagged" : "☆ Flag"}
                </button>
              )}
              {currentMeta && (
                <button
                  className="btn btn-sm"
                  title="Report a bug or problem with this question on GitHub"
                  onClick={() => setReportOpen(true)}
                >
                  ⚑ Report Issue
                </button>
              )}
            </div>

            {qDetail && (
              <div className="mcq-card">
                <div className="row">
                  <span className="pill pill-teal">{qDetail.domain}</span>
                  {qDetail.multi && <span className="pill pill-warn">Select all that apply</span>}
                  <span className="pill">{qDetail.weight} pts</span>
                </div>
                <h2 className="q-title" style={{ marginTop: 0 }}>{qDetail.title}</h2>
                <Markdown content={qDetail.markdown} />

                <div style={{ display: "flex", flexDirection: "column", gap: "0.55rem" }}>
                  {qDetail.options?.map((opt, idx) => {
                    const selected = (session.answers?.[qDetail.id] || []).includes(idx);
                    return (
                      <div key={idx} className={`mcq-option ${selected ? "selected" : ""}`} onClick={() => toggleOption(idx)}>
                        <input type={qDetail.multi ? "checkbox" : "radio"} checked={selected} readOnly style={{ marginTop: 3 }} />
                        <span>{opt}</span>
                      </div>
                    );
                  })}
                </div>

                {session.helpAllowed && (
                  <div className="row">
                    <button className="btn btn-sm" onClick={() => api.solution(qDetail.id).then((s) => setSolution(s.markdown))}>
                      Show Explanation
                    </button>
                  </div>
                )}
                {solution && (
                  <div className="callout callout-success">
                    <Markdown content={solution} />
                  </div>
                )}

                <div className="row" style={{ paddingTop: "0.5rem", borderTop: "1px solid var(--border)" }}>
                  <button className="btn" disabled={activeQ === 0} onClick={() => setActiveQ((x) => x - 1)}>
                    ← Previous
                  </button>
                  <span className="spacer" />
                  <button
                    className="btn btn-primary"
                    disabled={!session.questions || activeQ >= session.questions.length - 1}
                    onClick={() => setActiveQ((x) => x + 1)}
                  >
                    Next →
                  </button>
                </div>
              </div>
            )}
          </div>
        )}

        {confirmEnd && (
          <div className="dialog-backdrop" onClick={() => setConfirmEnd(false)}>
            <div className="dialog" role="dialog" onClick={(e) => e.stopPropagation()}>
              <h2>End and grade this attempt?</h2>
              <p className="muted" style={{ margin: 0, fontSize: "0.9rem" }}>
                Your answers and cluster state will be graded in parallel using the server-side verifier.
              </p>
              {flagged.size > 0 && (
                <div className="callout callout-warn">
                  <strong>{flagged.size} flagged question(s):</strong>{" "}
                  {session.questions?.map((q, i) => (flagged.has(q.id) ? (
                    <button key={q.id} className="btn btn-sm" style={{ margin: "0 0.25rem" }} onClick={() => { setActiveQ(i); setConfirmEnd(false); }}>
                      #{i + 1}
                    </button>
                  ) : null))}
                </div>
              )}
              {session.questions && session.questions.some((q) => !viewed.has(q.id)) && (
                <div className="callout">
                  <strong>Unseen tasks:</strong>{" "}
                  {session.questions.map((q, i) => (!viewed.has(q.id) ? (
                    <button key={q.id} className="btn btn-sm" style={{ margin: "0 0.25rem" }} onClick={() => { setActiveQ(i); setConfirmEnd(false); }}>
                      #{i + 1}
                    </button>
                  ) : null))}
                </div>
              )}
              <div className="dialog-actions">
                <button className="btn" onClick={() => setConfirmEnd(false)}>Cancel</button>
                <button className="btn btn-danger" onClick={endExam}>End &amp; Grade</button>
              </div>
            </div>
          </div>
        )}

        {helpOpen && (
          <div className="dialog-backdrop" onClick={() => setHelpOpen(false)}>
            <div className="dialog" role="dialog" onClick={(e) => e.stopPropagation()}>
              <h2>Shortcuts &amp; Controls</h2>
              <ul style={{ margin: 0, paddingLeft: "1.2rem", lineHeight: 1.8, fontSize: "0.9rem" }}>
                <li><code>[</code> / <code>]</code> — Previous / Next task</li>
                <li><code>Cmd+K</code> / <code>Ctrl+K</code> — Open Command Palette</li>
                <li><code>f</code> — Flag / unflag current task for review</li>
                <li><code>t</code> — Open exam cheat-sheet &amp; tips</li>
                <li><code>?</code> — Toggle this help dialog</li>
                <li>Drag the vertical divider between the task pane and terminal to resize</li>
                <li>Click <strong>Copy exports</strong> on seeded values to paste shell variables straight into the terminal</li>
                <li>Click <strong>Copy</strong> on any fenced code block to copy directly</li>
              </ul>
              <div className="dialog-actions">
                <button className="btn btn-primary" onClick={() => setHelpOpen(false)}>Close</button>
              </div>
            </div>
          </div>
        )}

        {tipsOpen && (
          <div className="dialog-backdrop" onClick={() => setTipsOpen(false)}>
            <div className="dialog" role="dialog" style={{ maxWidth: 680, maxHeight: "82vh", overflowY: "auto" }} onClick={(e) => e.stopPropagation()}>
              <div className="row">
                <h2 style={{ margin: 0 }}>Exam Cheat Sheet &amp; Tips</h2>
                <span className="spacer" />
                <button className="btn btn-sm" onClick={() => setTipsOpen(false)}>Close</button>
              </div>
              <Markdown content={tipsMd} />
            </div>
          </div>
        )}
      </div>
    );
  }

  // ENDED: SCORE SCREEN
  if (session.state === "ended" && results) {
    const sortedDomains = [...results.domains].sort(
      (a, b) => (a.total ? a.earned / a.total : 0) - (b.total ? b.earned / b.total : 0)
    );
    return (
      <div className="app-shell">
        <header className="navbar">
          <div className="navbar-left">
            <button className="brand-btn" onClick={backToLobby}>
              <span className="brand-mark">KF</span>
              <span>kube-forge</span>
            </button>
            <div className="nav-crumbs">
              <span>/</span>
              <span className="nav-crumb-current">{results.certification} Results</span>
            </div>
          </div>
          <div className="navbar-right">
            <UpdateVersionPill ctrl={ota} />
            <button className="btn btn-ghost btn-sm" onClick={() => setSettingsOpen(true)} title="Settings">⚙</button>
            <button className="btn btn-ghost btn-sm" onClick={cycleTheme}>{theme === "dark" ? "☾" : theme === "light" ? "☀" : "◐"}</button>
            <button className="btn btn-primary btn-sm" onClick={backToLobby}>New Attempt</button>
          </div>
        </header>

        <UpdateBanner ctrl={ota} />
        {renderGlobalModals()}

        <main className="page">
          <div className={`score-banner ${results.passed ? "passed" : "failed"}`}>
            <div>
              <div className="row" style={{ marginBottom: "0.4rem" }}>
                <span className={`pill ${results.passed ? "pill-green" : "pill-danger"}`}>
                  {results.passed ? "PASSED" : "BELOW THRESHOLD"}
                </span>
                <span className="pill">{results.mode}</span>
                <span className="pill pill-warn">seed: {results.seed}</span>
              </div>
              <div className="score-figure">{results.percent}%</div>
              <p className="muted" style={{ margin: "0.35rem 0 0", fontSize: "0.88rem" }}>
                Passing score: {results.passingScore}% · Earned {results.earned}/{results.total} pts
                {results.pointsPercent !== undefined && results.pointsPercent !== results.percent ? ` (${results.pointsPercent}% unweighted)` : ""} · Graded in {results.durationMs}ms
              </p>
            </div>
            <div className="row">
              {(() => {
                const failedIds = results.questions.filter((q) => q.verdict !== "correct").map((q) => q.id);
                return failedIds.length > 0 ? (
                  <button
                    className="btn btn-primary"
                    disabled={starting}
                    onClick={() => retryFailed(results.bankId, results.seed, failedIds)}
                    title="Re-runs the exact concepts you missed with fresh namespaces & resource names"
                  >
                    {starting ? "Starting..." : `Retry Failed (${failedIds.length}) · Fresh Names`}
                  </button>
                ) : null;
              })()}
              <button className="btn" onClick={() => downloadReport(results)}>Download Report (.md)</button>
              <button className="btn" onClick={() => exportPIR(results)}>Export PIR (.md)</button>
              <button className="btn" onClick={() => replaySeed(results.bankId, results.seed)}>Replay seed {results.seed}</button>
              <button className="btn" onClick={backToLobby}>Back to Exams</button>
            </div>
          </div>

          <div className="score-grid">
            <section className="panel">
              <h2>Domain Breakdown (weakest first)</h2>
              {sortedDomains.map((d) => {
                const p = d.total ? Math.round((d.earned * 100) / d.total) : 0;
                const fill = p >= results.passingScore ? "pass" : p >= 40 ? "warn" : "danger";
                return (
                  <div key={d.domain} className="domain-row">
                    <div className="domain-row-head">
                      <span>{d.domain}</span>
                      <strong>{p}%</strong>
                    </div>
                    <div className="bar-track">
                      <div className={`bar-fill ${fill}`} style={{ width: `${p}%` }} />
                    </div>
                    <span className="muted" style={{ fontSize: "0.75rem" }}>
                      {d.earned}/{d.total} pts · {Math.round(d.weightPct)}% exam weight
                    </span>
                  </div>
                );
              })}
            </section>

            <section className="panel">
              <h2>Per-Task Verdicts &amp; Explanations</h2>
              {results.questions.map((q) => (
                <details key={q.id} className="verdict-item" open={q.verdict !== "correct"}>
                  <summary>
                    <div className="row">
                      <span className={`pill ${q.verdict === "correct" ? "pill-green" : q.verdict === "partial" ? "pill-warn" : "pill-danger"}`}>
                        {q.verdict}
                      </span>
                      <span>{q.id}: {q.title}</span>
                    </div>
                    <span className="mono-dim">
                      {q.timeSpentSeconds ? `${q.timeSpentSeconds}s · ` : ""}{q.earned}/{q.total} pts
                    </span>
                  </summary>
                  <div className="verdict-body">
                    {q.checks?.map((c) => (
                      <div key={c.id} className={`check-row ${c.passed ? "check-pass" : "check-fail"}`}>
                        <span>{c.passed ? "✓" : "✗"}</span>
                        <div style={{ flex: 1 }}>
                          <div><strong>{c.desc}</strong> ({c.earned}/{c.points} pts) — {c.message}</div>
                          {c.why && <div className="muted" style={{ fontSize: "0.78rem" }}>{c.why}</div>}
                          {!c.passed && (c.actual || c.expect) && (
                            <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 6, marginTop: 4, fontSize: 11, fontFamily: "monospace" }}>
                              <div style={{ background: "rgba(239,68,68,0.12)", border: "1px solid rgba(239,68,68,0.35)", borderRadius: 5, padding: "3px 6px" }}>
                                <strong>Actual:</strong> {c.actual || "(missing)"}
                              </div>
                              <div style={{ background: "rgba(16,185,129,0.12)", border: "1px solid rgba(16,185,129,0.35)", borderRadius: 5, padding: "3px 6px" }}>
                                <strong>Expected:</strong> {c.expect || "(healthy)"}
                              </div>
                            </div>
                          )}
                        </div>
                      </div>
                    ))}
                    {q.options && (
                      <div style={{ fontSize: "0.84rem" }}>
                        {q.options.map((opt, idx) => {
                          const isCorrect = q.correct?.includes(idx);
                          const isSel = q.selected?.includes(idx);
                          return (
                            <div key={idx} style={{ color: isCorrect ? "var(--success)" : isSel ? "var(--danger)" : "var(--text-secondary)", margin: "0.2rem 0" }}>
                              {isCorrect ? "✓" : isSel ? "✗" : "·"} {opt}
                            </div>
                          );
                        })}
                      </div>
                    )}
                    {q.solution && (
                      <div className="callout">
                        <strong style={{ fontSize: "0.8rem", textTransform: "uppercase", letterSpacing: "0.05em" }}>Solution</strong>
                        <Markdown content={q.solution} />
                      </div>
                    )}
                  </div>
                </details>
              ))}
            </section>
          </div>

          {bookmarks.length > 0 && (
            <section className="panel" style={{ marginTop: "1.25rem" }}>
              <div className="row" style={{ marginBottom: "0.65rem" }}>
                <h2 style={{ margin: 0 }}>Saved Bookmarks ({bookmarks.length})</h2>
                <span className="spacer" />
                <button
                  className="btn btn-sm"
                  onClick={() => {
                    setBookmarks([]);
                    localStorage.removeItem("kf.bookmarks");
                  }}
                >
                  Clear Bookmarks
                </button>
              </div>
              <div style={{ display: "flex", flexDirection: "column", gap: "0.4rem" }}>
                {bookmarks.map((bm) => (
                  <div key={bm.key} className="row" style={{ padding: "0.4rem 0.65rem", border: "1px solid var(--border)", borderRadius: 8 }}>
                    <span className="pill pill-blue">{bm.bankId}</span>
                    <code>{bm.qid}</code>
                    <span style={{ fontSize: "0.88rem" }}>{bm.title}</span>
                    <span className="spacer" />
                    <button
                      className="btn btn-sm"
                      onClick={() => { setSelectedBankId(bm.bankId); setPickedDomains([]); setScreen("mode"); }}
                    >
                      Practice
                    </button>
                    <button
                      className="btn btn-ghost btn-sm"
                      onClick={() => toggleBookmark(bm.bankId, bm.qid, bm.title)}
                    >
                      Remove
                    </button>
                  </div>
                ))}
              </div>
            </section>
          )}
        </main>
      </div>
    );
  }

  // IDLE SHELL: EXAMS / MODE / PROGRESS
  const passedTracks = banks.filter((b) => bestByBank[b.id]?.passed).length;

  return (
    <div className="app-shell">
      <header className="navbar">
        <div className="navbar-left">
          <button className="brand-btn" onClick={() => setScreen("exams")}>
            <span className="brand-mark">KF</span>
            <span>kube-forge</span>
          </button>
          <nav className="nav-links">
            <button className={`nav-link ${screen === "exams" || screen === "mode" ? "active" : ""}`} onClick={() => setScreen("exams")}>
              Exams
            </button>
            <button className={`nav-link ${screen === "progress" ? "active" : ""}`} onClick={() => setScreen("progress")}>
              Progress
            </button>
          </nav>
        </div>
        <div className="navbar-right">
          {isWasmMode() ? (
            <span className="pill pill-warn">NIGHTLY · Browser WASM</span>
          ) : (
            <span className="pill pill-blue">k3s lite + xterm.js</span>
          )}
          <span className="pill pill-green">answer-key isolated</span>
          <button className="btn btn-sm" onClick={() => setHubOpen(true)}>⚡ SRE Hub</button>
          <button className="btn btn-sm" onClick={() => setReportOpen(true)}>Report Issue</button>
          <UpdateVersionPill ctrl={ota} />
          <button className="btn btn-ghost btn-sm" onClick={() => setSettingsOpen(true)} title="Settings">⚙</button>
          <button className="btn btn-ghost btn-sm" onClick={cycleTheme} title={`Theme: ${theme}`}>
            {theme === "dark" ? "☾" : theme === "light" ? "☀" : "◐"}
          </button>
        </div>
      </header>

      <UpdateBanner ctrl={ota} />
      {renderGlobalModals()}
      {error && <div className="callout callout-danger" style={{ borderRadius: 0 }}>{error}</div>}

      {screen === "exams" && (
        <main className="page">
          <div className="page-head">
            <div>
              <h1>Exams</h1>
              <p className="page-lead">
                Timed Kubernetes practice built on lightweight <code>k3s</code>, browser-native <code>xterm.js</code>,
                seeded randomized tasks, Gateway API, and true answer-key isolation.
              </p>
              {sysInfo && (
                <div className="row" style={{ marginTop: "0.75rem", flexWrap: "wrap" }}>
                  <span className="pill pill-blue">{sysInfo.totalQuestions} original questions</span>
                  <span className="pill">
                    Host RAM: {(sysInfo.hostRamMB / 1024).toFixed(1)} GB · {sysInfo.cpus} CPUs ({sysInfo.arch})
                  </span>
                  {sysInfo.orbstackLimitMB > 0 && (
                    <span className="pill pill-green">
                      OrbStack cap: {(sysInfo.orbstackLimitMB / 1024).toFixed(1)} GB dynamic
                    </span>
                  )}
                  <span className="pill pill-teal">
                    Server RAM: {sysInfo.processAllocMB.toFixed(1)} MB
                  </span>
                  {labHealth && (
                    <>
                      <span className={`pill ${labHealth.clusterReady ? "pill-green" : "pill-danger"}`}>
                        k3s {labHealth.clusterReady ? "ready" : "offline"}
                      </span>
                      <span className={`pill ${labHealth.gatewayCRDs >= 5 ? "pill-green" : "pill-warn"}`}>
                        Gateway CRDs: {labHealth.gatewayCRDs}
                      </span>
                      <span className={`pill ${labHealth.desktopReady ? "pill-green" : "pill-warn"}`}>
                        noVNC {labHealth.desktopReady ? "ready" : "off"}
                      </span>
                    </>
                  )}
                </div>
              )}
            </div>
            <div className="coverage">
              <div className="coverage-head">
                <span className="coverage-label">Track coverage</span>
                <span className="coverage-value">{passedTracks} of {banks.length} passed</span>
              </div>
              <div className="coverage-bar">
                {banks.map((b) => {
                  const st = bestByBank[b.id];
                  return <span key={b.id} className={`coverage-seg ${st?.passed ? "passed" : st?.count ? "attempted" : ""}`} />;
                })}
              </div>
            </div>
          </div>

          <ul className={`exam-grid${uiSettings.compactCards ? " compact-cards" : ""}`}>
            {banks.map((b) => {
              const st = bestByBank[b.id];
              return (
                <li key={b.id}>
                  <article className="exam-card" data-engine={b.examType}>
                    <div className="exam-card-head">
                      <span className="exam-avatar">{b.certification}</span>
                      <div>
                        <div className="exam-card-title">
                          <h2>{b.certification}</h2>
                          <span className={`pill ${b.examType === "mcq" ? "pill-teal" : "pill-blue"}`}>
                            {b.examType === "mcq" ? "Multiple choice" : "Hands-on"}
                          </span>
                          {b.parameterized && <span className="pill pill-warn">Randomized</span>}
                        </div>
                        <p className="exam-subtitle">{CERT_NAMES[b.certification] || b.title}</p>
                      </div>
                    </div>

                    <dl className="exam-stats">
                      <div>
                        <dt>Duration</dt>
                        <dd>{fmtDuration(b.durationSeconds)}</dd>
                      </div>
                      <div>
                        <dt>{b.examType === "mcq" ? "Questions" : "Tasks"}</dt>
                        <dd>{b.poolSize > b.examLength ? `${b.examLength} / ${b.poolSize}` : b.examLength}</dd>
                      </div>
                      <div>
                        <dt>Passing</dt>
                        <dd>{b.passingScore}%</dd>
                      </div>
                    </dl>

                    {st ? (
                      <div className="exam-best">
                        <div className="exam-best-head">
                          <span>{st.passed ? "Best (Passed)" : `Best (${st.count} attempt${st.count > 1 ? "s" : ""})`}</span>
                          <strong>{st.best}%</strong>
                        </div>
                        <div className="bar-track">
                          <div className={`bar-fill ${st.passed ? "pass" : "warn"}`} style={{ width: `${st.best}%` }} />
                        </div>
                      </div>
                    ) : (
                      <p className="exam-desc">{b.description}</p>
                    )}

                    <div className="exam-card-actions">
                      <button
                        className="btn btn-primary"
                        onClick={() => {
                          setSelectedBankId(b.id);
                          setPickedDomains([]);
                          setScreen("mode");
                        }}
                      >
                        Choose {b.certification}
                      </button>
                      <span className="mono-dim">{b.provider === "none" ? "no cluster" : b.provider} · #{b.poolDigest}</span>
                    </div>
                  </article>
                </li>
              );
            })}
          </ul>

          <UpgradesPanel
            onStartBank={(bankId) => {
              setSelectedBankId(bankId);
              setPickedDomains([]);
              setScreen("mode");
            }}
            onReviewSRS={(bankId, qids) => {
              api.start(bankId, "training", "", [], false, { questionIds: qids })
                .then(() => refresh())
                .catch((e) => setError(e instanceof Error ? e.message : String(e)));
            }}
            onLaunchLab={(bankId, qid) => {
              api.start(bankId, "training", "", [], false, { questionIds: [qid] })
                .then(() => refresh())
                .catch((e) => setError(e instanceof Error ? e.message : String(e)));
            }}
          />

          <footer className="page-footer">
            kube-forge · Independent open-source simulator (original banks &amp; zero external Go dependencies) · Not affiliated with CNCF, The Linux Foundation, or PSI.
          </footer>
        </main>
      )}

      {screen === "mode" && selectedBank && (
        <main className="page">
          <div className="row" style={{ marginBottom: "0.75rem" }}>
            <button className="btn btn-ghost btn-sm" onClick={() => setScreen("exams")}>← All Exams</button>
            <span className="muted">/</span>
            <span className="pill pill-blue">{selectedBank.certification}</span>
          </div>
          <div className="page-head">
            <div>
              <h1>Choose a mode for {selectedBank.title}</h1>
              <p className="page-lead">
                Training lets you inspect hints, solutions, and run per-task checks mid-attempt.
                Mastery and Exam lock all help. All completed attempts record to Progress.
              </p>
            </div>
            <div className="row">
              <button className="btn" onClick={() => openTips(selectedBank.id)}>Exam Tips &amp; Cheat Sheet</button>
            </div>
          </div>

          <ul className="mode-grid">
            <li className="mode-card">
              <div className="mode-card-head">
                <h2>Training</h2>
                <span className="pill pill-green">Practice</span>
              </div>
              <p className="mode-clock">Untimed</p>
              <p className="mode-blurb">Learn at your own pace with live task checks, tiered hints, and reference solutions.</p>
              <ul className="mode-caps">
                <li className="mode-cap on"><span className="mode-cap-icon">✓</span> Hints &amp; solutions allowed</li>
                <li className="mode-cap on"><span className="mode-cap-icon">✓</span> Check individual tasks live</li>
                <li className="mode-cap"><span className="mode-cap-icon">×</span> Recorded in attempt history</li>
              </ul>
              <button className="btn" disabled={starting} onClick={() => startSession("training")} style={{ marginTop: "auto" }}>
                {starting ? "Starting..." : "Start Training"}
              </button>
            </li>

            <li className="mode-card recommended">
              <div className="mode-card-head">
                <h2>Mastery</h2>
                <span className="pill pill-blue">Recommended</span>
              </div>
              <p className="mode-clock">
                {fmtDuration(selectedBank.masterySeconds)}
                <span className="mode-clock-sub">half of {fmtDuration(selectedBank.durationSeconds)}</span>
              </p>
              <p className="mode-blurb">Build real exam speed under tighter time pressure with no hints or mid-run grading.</p>
              <ul className="mode-caps">
                <li className="mode-cap"><span className="mode-cap-icon">×</span> Hints &amp; solutions allowed</li>
                <li className="mode-cap"><span className="mode-cap-icon">×</span> Check individual tasks live</li>
                <li className="mode-cap on"><span className="mode-cap-icon">✓</span> Recorded in attempt history</li>
              </ul>
              <button className="btn btn-primary" disabled={starting} onClick={() => startSession("mastery")} style={{ marginTop: "auto" }}>
                {starting ? "Starting..." : "Start Mastery"}
              </button>
            </li>

            <li className="mode-card">
              <div className="mode-card-head">
                <h2>Exam</h2>
                <span className="pill">Full dress</span>
              </div>
              <p className="mode-clock">{fmtDuration(selectedBank.durationSeconds)}</p>
              <p className="mode-blurb">Full-length rehearsal at the published passing threshold ({selectedBank.passingScore}%).</p>
              <ul className="mode-caps">
                <li className="mode-cap"><span className="mode-cap-icon">×</span> Hints &amp; solutions allowed</li>
                <li className="mode-cap"><span className="mode-cap-icon">×</span> Check individual tasks live</li>
                <li className="mode-cap on"><span className="mode-cap-icon">✓</span> Recorded in attempt history</li>
              </ul>
              <button className="btn" disabled={starting} onClick={() => startSession("exam")} style={{ marginTop: "auto" }}>
                {starting ? "Starting..." : "Start Exam"}
              </button>
            </li>
          </ul>

          <section className="draw-panel">
            <div>
              <h2>Configure Draw &amp; Randomization</h2>
              <p className="muted" style={{ margin: "0.2rem 0 0", fontSize: "0.86rem" }}>
                Narrow the attempt to specific domains, replay a previous seed, or boost weak areas from history.
              </p>
            </div>
            <div className="draw-chips" role="group">
              <button type="button" className="draw-chip" aria-pressed={pickedDomains.length === 0} onClick={() => setPickedDomains([])}>
                All domains
              </button>
              {selectedBank.domains.map((d) => (
                <button key={d} type="button" className="draw-chip" aria-pressed={pickedDomains.includes(d)} onClick={() => toggleDomain(d)}>
                  {d}
                </button>
              ))}
            </div>
            <div className="draw-options">
              <label className="row">
                <span>Replay seed:</span>
                <input
                  type="text"
                  className="input"
                  placeholder="6 hex (optional)"
                  value={seed}
                  onChange={(e) => setSeed(e.target.value)}
                  style={{ width: 150 }}
                />
              </label>
              <label className="row" style={{ cursor: "pointer" }}>
                <input type="checkbox" checked={adaptive} onChange={(e) => setAdaptive(e.target.checked)} />
                <span>Adaptive weak-domain boost</span>
              </label>
            </div>
          </section>
        </main>
      )}

      {screen === "progress" && (
        <main className="page">
          <div className="page-head">
            <div>
              <h1>Progress</h1>
              <p className="page-lead">Every completed Training, Mastery, and Exam attempt is stored locally on your machine.</p>
            </div>
            <div className="row">
              {isWasmMode() ? (
                <button
                  className="btn btn-sm"
                  onClick={() => {
                    const blob = new Blob([JSON.stringify(history, null, 2)], { type: "application/json" });
                    const url = URL.createObjectURL(blob);
                    const a = document.createElement("a");
                    a.href = url;
                    a.download = "kube-forge-history.json";
                    a.click();
                    URL.revokeObjectURL(url);
                  }}
                >
                  Export JSON
                </button>
              ) : (
                <a className="btn btn-sm" href="/api/history/export" download="kube-forge-history.json">Export JSON</a>
              )}
              <button className="btn btn-sm" onClick={() => fileInputRef.current?.click()}>Import JSON</button>
              <input
                ref={fileInputRef}
                type="file"
                accept="application/json,.json"
                hidden
                onChange={handleImportFile}
              />
              {history.length > 0 && (
                <button
                  className="btn btn-danger btn-sm"
                  onClick={async () => {
                    await api.clearHistory();
                    await refresh();
                  }}
                >
                  Clear History
                </button>
              )}
            </div>
          </div>

          {importMsg && (
            <div className="callout callout-success" style={{ marginBottom: "1rem" }}>
              {importMsg}
            </div>
          )}

          {analytics && analytics.totalAttempts > 0 && (
            <section className="panel" style={{ marginBottom: "1.25rem" }}>
              <div className="row" style={{ flexWrap: "wrap", gap: "0.75rem", marginBottom: "1rem" }}>
                <div className="callout" style={{ flex: 1, minWidth: 140, margin: 0 }}>
                  <div className="muted" style={{ fontSize: "0.72rem", textTransform: "uppercase" }}>Total Attempts</div>
                  <div style={{ fontSize: "1.55rem", fontWeight: 700 }}>{analytics.totalAttempts}</div>
                </div>
                <div className="callout" style={{ flex: 1, minWidth: 140, margin: 0 }}>
                  <div className="muted" style={{ fontSize: "0.72rem", textTransform: "uppercase" }}>Pass Rate</div>
                  <div style={{ fontSize: "1.55rem", fontWeight: 700, color: analytics.passRate >= 66 ? "var(--success)" : "var(--warning)" }}>{analytics.passRate}%</div>
                </div>
                <div className="callout" style={{ flex: 1, minWidth: 140, margin: 0 }}>
                  <div className="muted" style={{ fontSize: "0.72rem", textTransform: "uppercase" }}>Pass Streak</div>
                  <div style={{ fontSize: "1.55rem", fontWeight: 700 }}>{analytics.currentStreak} <span className="muted" style={{ fontSize: "0.8rem", fontWeight: 400 }}>(best {analytics.bestStreak})</span></div>
                </div>
                {analytics.recommendBank && (
                  <div className="callout callout-warn" style={{ flex: 1.4, minWidth: 200, margin: 0 }}>
                    <div style={{ fontSize: "0.72rem", textTransform: "uppercase" }}>Recommended Next</div>
                    <div className="row" style={{ marginTop: "0.2rem" }}>
                      <strong>{analytics.recommendBank}</strong>
                      <span className="spacer" />
                      <button className="btn btn-sm btn-primary" onClick={() => { setSelectedBankId(analytics.recommendBank!); setPickedDomains([]); setScreen("mode"); }}>
                        Practice →
                      </button>
                    </div>
                  </div>
                )}
              </div>

              {analytics.trend.length >= 2 && (() => {
                const W = 720;
                const H = 120;
                const pad = 16;
                const pts = analytics.trend.map((p, i) => {
                  const x = pad + (i * (W - pad * 2)) / Math.max(1, analytics.trend.length - 1);
                  const y = H - pad - (Math.min(100, Math.max(0, p.percent)) * (H - pad * 2)) / 100;
                  return { x, y, ...p };
                });
                const line = pts.map((p) => `${p.x},${p.y}`).join(" ");
                const y66 = H - pad - (66 * (H - pad * 2)) / 100;
                return (
                  <div style={{ marginBottom: "1rem" }}>
                    <div className="muted" style={{ fontSize: "0.76rem", marginBottom: "0.3rem" }}>Score Trend (dashed line = 66% pass mark)</div>
                    <svg viewBox={`0 0 ${W} ${H}`} style={{ width: "100%", height: 120, background: "rgba(59,130,246,0.04)", borderRadius: 10, border: "1px solid var(--border)" }}>
                      <line x1={pad} y1={y66} x2={W - pad} y2={y66} stroke="var(--success)" strokeDasharray="4 4" strokeOpacity="0.6" />
                      <polyline fill="none" stroke="var(--accent)" strokeWidth="2.5" points={line} />
                      {pts.map((p) => (
                        <circle key={p.id} cx={p.x} cy={p.y} r="4.5" fill={p.passed ? "var(--success)" : "var(--danger)"}>
                          <title>{`${p.certification} (${p.bankId}): ${p.percent}%`}</title>
                        </circle>
                      ))}
                    </svg>
                  </div>
                );
              })()}

              <div className="row" style={{ flexWrap: "wrap", gap: "0.6rem" }}>
                {analytics.byBank.map((br) => (
                  <div key={br.bankId} className="callout" style={{ margin: 0, minWidth: 185, flex: "1 1 185px" }}>
                    <div className="row">
                      <strong>{br.certification}</strong>
                      <span className="muted" style={{ fontSize: "0.74rem" }}>{br.bankId}</span>
                      <span className="spacer" />
                      <span className={`pill ${br.ready ? "pill-green" : "pill-warn"}`}>{br.ready ? "Ready" : "Building"}</span>
                    </div>
                    <div className="muted" style={{ fontSize: "0.78rem", marginTop: "0.25rem" }}>
                      Recent avg: <strong>{br.recentAvg}%</strong> · Best: {br.bestPercent}%
                      {br.trendDelta !== 0 && (
                        <span style={{ color: br.trendDelta > 0 ? "var(--success)" : "var(--danger)", marginLeft: "0.4rem" }}>
                          {br.trendDelta > 0 ? `+${br.trendDelta}%` : `${br.trendDelta}%`}
                        </span>
                      )}
                    </div>
                  </div>
                ))}
              </div>
            </section>
          )}

          <div className="score-grid">
            <section className="panel">
              <h2>Weakest Domains</h2>
              {weakestDomains.length === 0 ? (
                <p className="muted" style={{ fontSize: "0.88rem" }}>Complete a Mastery or Exam attempt to populate domain analytics.</p>
              ) : (
                weakestDomains.map((d) => (
                  <div key={d.domain} className="domain-row">
                    <div className="domain-row-head">
                      <span>{d.domain}</span>
                      <strong>{d.pct}%</strong>
                    </div>
                    <div className="bar-track">
                      <div className={`bar-fill ${d.pct >= 75 ? "pass" : d.pct >= 50 ? "warn" : "danger"}`} style={{ width: `${d.pct}%` }} />
                    </div>
                  </div>
                ))
              )}
            </section>

            <section className="panel">
              <h2>Attempt History</h2>
              {history.length === 0 ? (
                <p className="muted" style={{ fontSize: "0.88rem" }}>No recorded attempts yet. Finish any Training, Mastery, or Exam run and click End &amp; Grade to track progress.</p>
              ) : (
                <table>
                  <thead>
                    <tr><th>Exam</th><th>Mode</th><th>Seed</th><th>Score</th><th>Result</th></tr>
                  </thead>
                  <tbody>
                    {history.map((a) => (
                      <tr key={a.id}>
                        <td><strong>{a.certification}</strong> <span className="muted">({a.bankId})</span></td>
                        <td>{a.mode}</td>
                        <td>
                          <code>{a.seed}</code>{" "}
                          <button className="btn btn-ghost btn-sm" style={{ padding: "0.1rem 0.35rem", fontSize: "0.72rem" }} onClick={() => replaySeed(a.bankId, a.seed)}>
                            Replay
                          </button>
                          {a.failedIds && a.failedIds.length > 0 && (
                            <>
                              {" "}
                              <button
                                className="btn btn-sm"
                                style={{ padding: "0.1rem 0.4rem", fontSize: "0.72rem" }}
                                onClick={() => retryFailed(a.bankId, a.seed, a.failedIds!)}
                                title="Retry missed tasks with fresh namespaces & resource names"
                              >
                                Retry ({a.failedIds.length})
                              </button>
                            </>
                          )}
                        </td>
                        <td>{a.percent}%</td>
                        <td><span className={`pill ${a.passed ? "pill-green" : "pill-danger"}`}>{a.passed ? "PASS" : "FAIL"}</span></td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              )}
            </section>
          </div>

          {bookmarks.length > 0 && (
            <section className="panel" style={{ marginTop: "1.25rem" }}>
              <div className="row" style={{ marginBottom: "0.65rem" }}>
                <h2 style={{ margin: 0 }}>Saved Bookmarks ({bookmarks.length})</h2>
                <span className="spacer" />
                <button
                  className="btn btn-sm"
                  onClick={() => {
                    setBookmarks([]);
                    localStorage.removeItem("kf.bookmarks");
                  }}
                >
                  Clear Bookmarks
                </button>
              </div>
              <div style={{ display: "flex", flexDirection: "column", gap: "0.4rem" }}>
                {bookmarks.map((bm) => (
                  <div key={bm.key} className="row" style={{ padding: "0.4rem 0.65rem", border: "1px solid var(--border)", borderRadius: 8 }}>
                    <span className="pill pill-blue">{bm.bankId}</span>
                    <code>{bm.qid}</code>
                    <span style={{ fontSize: "0.88rem" }}>{bm.title}</span>
                    <span className="spacer" />
                    <button
                      className="btn btn-sm"
                      onClick={() => { setSelectedBankId(bm.bankId); setPickedDomains([]); setScreen("mode"); }}
                    >
                      Practice
                    </button>
                    <button
                      className="btn btn-ghost btn-sm"
                      onClick={() => toggleBookmark(bm.bankId, bm.qid, bm.title)}
                    >
                      Remove
                    </button>
                  </div>
                ))}
              </div>
            </section>
          )}
        </main>
      )}
      {tipsOpen && (
        <div className="dialog-backdrop" onClick={() => setTipsOpen(false)}>
          <div className="dialog" role="dialog" style={{ maxWidth: 680, maxHeight: "82vh", overflowY: "auto" }} onClick={(e) => e.stopPropagation()}>
            <div className="row">
              <h2 style={{ margin: 0 }}>Exam Cheat Sheet &amp; Tips</h2>
              <span className="spacer" />
              <button className="btn btn-sm" onClick={() => setTipsOpen(false)}>Close</button>
            </div>
            <Markdown content={tipsMd} />
          </div>
        </div>
      )}
    </div>
  );
}
