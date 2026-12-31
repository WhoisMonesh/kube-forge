import type { Attempt, BankSummary, Results, SessionSnapshot } from "./api";
import {
  clientChaosHeal,
  clientChaosInject,
  clientChaosPreset,
  clientChaosProbe,
  computeClientRoadmaps,
  computeClientSRS,
  ensureSessionStaged,
  evaluateVfsCheck,
  extractFilesFromSetup,
  getClientTopology,
  getVfsDiff,
  getVfsFile,
  listVfsDiffSummary,
  saveVfsFile,
} from "./wasmRuntime";
import {
  WASM_SCHEMAS,
  WASM_SPRINTS,
  wasmClusterContexts,
  wasmDeleteSnapshot,
  wasmListSnapshots,
  wasmRestoreSnapshot,
  wasmSaveSnapshot,
  wasmSecurityEvents,
  wasmUseContext,
  wasmValidatePack,
  wasmWarRoomCreate,
  wasmWarRoomGet,
  wasmWarRoomSubmit,
} from "./wasmUpgrades";
import {
  cleanNonSystemNamespaces,
  clearSeededCache,
  ensureGatewayCRD,
  extractNamespacesFromScript,
  getActiveCluster,
  getInstalledGatewayCRDCount,
  getTabernetesNodes,
  getTabernetesOverview,
  gradeQuestionOnTabernetes,
  readFileFromTabernetes,
  runSetupInTabernetes,
  writeFileToTabernetes,
  type RenderedAssets,
} from "./tabernetesClient";

declare const __BUILD_ID__: string;

const HISTORY_KEY = "kf.wasm.history";

interface KfWasmRuntime {
  init: (bundleJson: string) => string;
  call: (method: string, path: string, body: string) => string;
  exec: (cmd: string) => string;
}

declare global {
  interface Window {
    Go?: new () => {
      importObject: WebAssembly.Imports;
      run: (instance: WebAssembly.Instance) => Promise<void>;
    };
    kfWasm?: KfWasmRuntime;
  }
}

export function isWasmMode(): boolean {
  if (import.meta.env.VITE_WASM_MODE === "1") return true;
  if (typeof window !== "undefined") {
    const q = new URLSearchParams(window.location.search);
    if (q.get("mode") === "wasm") return true;
  }
  return false;
}

let bootPromise: Promise<KfWasmRuntime> | null = null;
let lastResults: Results | null = null;
let lastCleanedSessionKey = "";
const lastPushedFiles = new Map<string, string>();
const chaosRestoreOps = new Map<string, () => Promise<void>>();

async function applyLiveChaosInTabernetes(
  cluster: NonNullable<ReturnType<typeof getActiveCluster>>,
  fault: string
): Promise<void> {
  try {
    if (fault === "dns-down") {
      const r = await cluster.kubectl("get", "deploy/coredns", "-n", "kube-system", "-o", "jsonpath={.spec.replicas}");
      const parsed = parseInt((r.stdout || "").trim(), 10);
      const orig = !Number.isNaN(parsed) && parsed >= 1 ? String(parsed) : "1";
      await cluster.kubectl("scale", "deploy/coredns", "-n", "kube-system", "--replicas=0");
      chaosRestoreOps.set("dns-down", async () => {
        await cluster.kubectl("scale", "deploy/coredns", "-n", "kube-system", `--replicas=${orig}`);
      });
      return;
    }
    if (fault === "scale-zero") {
      const r = await cluster.kubectl("get", "deployments", "-A", "-o", "json");
      const items = r.exitCode === 0 && r.stdout ? ((JSON.parse(r.stdout) as { items?: { metadata?: { name?: string; namespace?: string }; spec?: { replicas?: number } }[] }).items || []) : [];
      const target = items.find((d) => d.metadata?.namespace && d.metadata.namespace !== "kube-system");
      if (target?.metadata?.name && target.metadata.namespace) {
        const ns = target.metadata.namespace;
        const name = target.metadata.name;
        const orig = Math.max(1, target.spec?.replicas ?? 1);
        await cluster.kubectl("scale", `deploy/${name}`, "-n", ns, "--replicas=0");
        chaosRestoreOps.set("scale-zero", async () => {
          await cluster.kubectl("scale", `deploy/${name}`, "-n", ns, `--replicas=${orig}`);
        });
      }
      return;
    }
    if (fault === "oom-crash" || fault === "metrics-drop") {
      const r = await cluster.kubectl("get", "deployments", "-A", "-o", "json");
      const items = r.exitCode === 0 && r.stdout ? ((JSON.parse(r.stdout) as { items?: { metadata?: { name?: string; namespace?: string } }[] }).items || []) : [];
      const target = items.find((d) => d.metadata?.namespace && d.metadata.namespace !== "kube-system");
      if (target?.metadata?.name && target.metadata.namespace) {
        const ns = target.metadata.namespace;
        const name = target.metadata.name;
        if (fault === "oom-crash") {
          await cluster.kubectl("annotate", `deploy/${name}`, "-n", ns, "kube-forge.io/chaos=oom-16mi", "--overwrite");
          chaosRestoreOps.set("oom-crash", async () => {
            await cluster.kubectl("annotate", `deploy/${name}`, "-n", ns, "kube-forge.io/chaos-");
          });
        } else {
          await cluster.kubectl("annotate", `deploy/${name}`, "-n", ns, "prometheus.io/path=/broken-metrics", "--overwrite");
          chaosRestoreOps.set("metrics-drop", async () => {
            await cluster.kubectl("annotate", `deploy/${name}`, "-n", ns, "prometheus.io/path=/metrics", "--overwrite");
          });
        }
      }
      return;
    }
    if (fault === "apiserver-down") {
      await cluster.kubectl("annotate", "ns", "kube-system", "kube-forge.io/chaos-apiserver=degraded", "--overwrite");
      chaosRestoreOps.set("apiserver-down", async () => {
        await cluster.kubectl("annotate", "ns", "kube-system", "kube-forge.io/chaos-apiserver-");
      });
      return;
    }
    await cluster.kubectl("annotate", "ns", "default", `kube-forge.io/chaos-${fault}=active`, "--overwrite");
    chaosRestoreOps.set(fault, async () => {
      await cluster.kubectl("annotate", "ns", "default", `kube-forge.io/chaos-${fault}-`);
    });
  } catch {
    // non-fatal — topology snapshot remains authoritative
  }
}

async function healLiveChaosInTabernetes(fault: string): Promise<void> {
  if (!fault || fault === "all") {
    const ops = Array.from(chaosRestoreOps.values());
    chaosRestoreOps.clear();
    for (const op of ops) await op().catch(() => {});
    return;
  }
  const op = chaosRestoreOps.get(fault);
  if (op) {
    chaosRestoreOps.delete(fault);
    await op().catch(() => {});
  }
}

async function ensureSessionClusterClean(
  cluster: NonNullable<ReturnType<typeof getActiveCluster>>,
  w: KfWasmRuntime,
  snap: SessionSnapshot,
  forceClean = false,
  activeQuestionId?: string
): Promise<number> {
  const key = `${snap.bankId}:${snap.seed}:${activeQuestionId || "all"}`;
  if (!forceClean && lastCleanedSessionKey === key) return 0;
  const keepNs = new Set<string>();
  const questions = activeQuestionId
    ? snap.questions?.filter((qm) => qm.id === activeQuestionId) || []
    : snap.questions || [];
  for (const qm of questions) {
    const assets = rawWasmCall<RenderedAssets>(w, "GET", `/api/internal/question-assets/${qm.id}`);
    for (const ns of extractNamespacesFromScript(assets.setup || "")) keepNs.add(ns);
  }
  const deleted = await cleanNonSystemNamespaces(cluster, keepNs);
  await ensureGatewayCRD(cluster);
  lastCleanedSessionKey = key;
  return deleted;
}

async function pullIfEditedInTabernetes(
  cluster: ReturnType<typeof getActiveCluster>,
  path: string
): Promise<void> {
  if (!cluster || !path.startsWith("/opt/course/")) return;
  const rawTab = await readFileFromTabernetes(cluster, path);
  if (rawTab === null) return;
  const tabContent = rawTab.replace(/\r\n/g, "\n");
  const prev = lastPushedFiles.get(path)?.replace(/\r\n/g, "\n");
  if (prev !== undefined && tabContent !== prev && tabContent.trimEnd() !== prev.trimEnd()) {
    saveVfsFile(path, tabContent);
    lastPushedFiles.set(path, tabContent);
  }
}

async function syncCapstoneFilesFromTabernetes(
  cluster: ReturnType<typeof getActiveCluster>,
  qid: string
): Promise<void> {
  if (!cluster) return;
  const prefix = `/opt/course/capstone/${qid}/`;
  const sum = listVfsDiffSummary();
  for (const p of sum.all) {
    if (p.startsWith(prefix)) {
      await pullIfEditedInTabernetes(cluster, p);
    }
  }
}

function loadScript(src: string): Promise<void> {
  return new Promise((resolve, reject) => {
    const s = document.createElement("script");
    s.src = src;
    s.async = true;
    s.onload = () => resolve();
    s.onerror = () => reject(new Error(`failed to load ${src}`));
    document.head.appendChild(s);
  });
}

function loadLocalHistory(): Attempt[] {
  try {
    const raw = localStorage.getItem(HISTORY_KEY);
    if (!raw) return [];
    const parsed = JSON.parse(raw);
    return Array.isArray(parsed) ? (parsed as Attempt[]) : [];
  } catch {
    return [];
  }
}

function saveLocalHistory(attempts: Attempt[]) {
  try {
    localStorage.setItem(HISTORY_KEY, JSON.stringify(attempts.slice(0, 200)));
  } catch {
    // ignore storage quota errors
  }
}

export function ensureWasm(): Promise<KfWasmRuntime> {
  if (bootPromise) return bootPromise;
  bootPromise = (async () => {
    const base = import.meta.env.BASE_URL || "/";
    const v = encodeURIComponent(typeof __BUILD_ID__ !== "undefined" ? __BUILD_ID__ : "dev");
    if (!window.Go) {
      await loadScript(`${base}wasm/wasm_exec.js?v=${v}`);
    }
    if (!window.Go) {
      throw new Error("Go WASM runtime (wasm_exec.js) did not initialize");
    }
    const go = new window.Go();
    const [wasmResp, bundleResp] = await Promise.all([
      fetch(`${base}wasm/kf-engine.wasm?v=${v}`),
      fetch(`${base}wasm/banks.json?v=${v}`),
    ]);
    if (!wasmResp.ok) throw new Error(`failed to fetch kf-engine.wasm (${wasmResp.status})`);
    if (!bundleResp.ok) throw new Error(`failed to fetch banks.json (${bundleResp.status})`);

    const [wasmBytes, bundleText] = await Promise.all([wasmResp.arrayBuffer(), bundleResp.text()]);
    const { instance } = await WebAssembly.instantiate(wasmBytes, go.importObject);
    void go.run(instance);

    for (let i = 0; i < 40 && !window.kfWasm; i++) {
      await new Promise((r) => setTimeout(r, 15));
    }
    if (!window.kfWasm) {
      throw new Error("kfWasm failed to register on window");
    }
    const initRes = JSON.parse(window.kfWasm.init(bundleText)) as { error?: string };
    if (initRes.error) throw new Error(initRes.error);

    // Hydrate persisted browser history into the WASM engine
    const saved = loadLocalHistory();
    if (saved.length > 0) {
      window.kfWasm.call("POST", "/api/history/import", JSON.stringify(saved));
    }
    return window.kfWasm;
  })();
  return bootPromise;
}

function rawWasmCall<T>(w: KfWasmRuntime, method: string, url: string, body?: string): T {
  const raw = w.call(method, url, body ?? "");
  const parsed = JSON.parse(raw) as T & { error?: string };
  if (parsed && typeof parsed === "object" && "error" in parsed && parsed.error) {
    throw new Error(parsed.error);
  }
  return parsed;
}

function gradeCapstoneQuestion(w: KfWasmRuntime, snap: SessionSnapshot, qid: string) {
  const assets = rawWasmCall<RenderedAssets & { checks?: Array<Record<string, unknown>> }>(w, "GET", `/api/internal/question-assets/${qid}`);
  const results = (assets.checks || []).map((c) => evaluateVfsCheck(c as never) || {
    id: String(c.id || ""), desc: String(c.desc || ""), kind: String(c.kind || ""),
    points: Number(c.points || 0), earned: 0, passed: false, message: "unsupported check",
  });
  const earned = results.reduce((s, r) => s + r.earned, 0);
  const total = results.reduce((s, r) => s + r.points, 0);
  return {
    id: qid,
    title: snap.questions?.find((x) => x.id === qid)?.title || qid,
    domain: snap.questions?.find((x) => x.id === qid)?.domain || "",
    earned, total,
    verdict: (total > 0 && earned >= total ? "correct" : earned > 0 ? "partial" : "failed") as "correct" | "partial" | "failed",
    checks: results,
  };
}

function restageVfsForSession(w: KfWasmRuntime, snap: SessionSnapshot, onlyQid?: string) {
  if (snap.examType !== "hands-on" || !snap.questions?.length) return;
  const targets = onlyQid ? snap.questions.filter((q) => q.id === onlyQid) : snap.questions;
  const stagedFiles: Record<string, string> = {};
  for (const qm of targets) {
    const assets = rawWasmCall<RenderedAssets>(w, "GET", `/api/internal/question-assets/${qm.id}`);
    Object.assign(stagedFiles, extractFilesFromSetup(assets.setup || ""));
  }
  if (onlyQid) {
    for (const [p, content] of Object.entries(stagedFiles)) {
      saveVfsFile(p, content);
    }
    return;
  }
  ensureSessionStaged(`${snap.bankId}:${snap.seed}`, stagedFiles, true);
}

async function gradeAllOnTabernetes(w: KfWasmRuntime): Promise<Results> {
  const snap = rawWasmCall<SessionSnapshot>(w, "GET", "/api/session");
  const baseRes = rawWasmCall<Results>(w, "POST", "/api/questions/check-all");
  const cluster = getActiveCluster();
  const isCapstone = snap.bankId === "capstone-incidents";
  if ((!cluster && !isCapstone) || snap.examType !== "hands-on" || !snap.questions?.length) {
    return baseRes;
  }
  const t0 = performance.now();
  const questions = [];
  let earned = 0;
  let total = 0;
  for (const qm of snap.questions) {
    if (isCapstone) {
      await syncCapstoneFilesFromTabernetes(cluster, qm.id);
    }
    const qr = isCapstone
      ? gradeCapstoneQuestion(w, snap, qm.id)
      : await gradeQuestionOnTabernetes(cluster!, rawWasmCall<RenderedAssets>(w, "GET", `/api/internal/question-assets/${qm.id}`));
    questions.push(qr);
    earned += qr.earned;
    total += qr.total;
  }
  const domMap = new Map<string, { domain: string; earned: number; total: number; weightPct: number; questionCount: number }>();
  for (const d of baseRes.domains || []) {
    domMap.set(d.domain, { ...d, earned: 0, total: 0, questionCount: 0 });
  }
  for (const qr of questions) {
    const cur = domMap.get(qr.domain) || { domain: qr.domain, earned: 0, total: 0, weightPct: 1, questionCount: 0 };
    cur.earned += qr.earned;
    cur.total += qr.total;
    cur.questionCount++;
    domMap.set(qr.domain, cur);
  }
  let wSum = 0;
  let wScore = 0;
  const domains = [...domMap.values()].sort((a, b) => a.domain.localeCompare(b.domain));
  for (const d of domains) {
    if (d.total > 0) {
      const wt = d.weightPct > 0 ? d.weightPct : 1;
      wSum += wt;
      wScore += wt * (d.earned / d.total);
    }
  }
  const percent = wSum > 0 ? Math.round((wScore * 100) / wSum) : 0;
  const pointsPercent = total > 0 ? Math.round((earned * 100) / total) : 0;
  const res: Results = {
    ...baseRes,
    earned,
    total,
    percent,
    pointsPercent,
    passed: percent >= baseRes.passingScore,
    durationMs: Math.round(performance.now() - t0),
    questions,
    domains,
  };
  lastResults = res;
  return res;
}

export async function wasmCall<T>(method: string, url: string, body?: string): Promise<T> {
  const w = await ensureWasm();
  const path = url.split("?")[0];
  const cluster = getActiveCluster();

  // Route live cluster metadata straight from Tabernetes when booted
  if (path === "/api/info") {
    const base = rawWasmCall<Record<string, unknown>>(w, method, url, body);
    const ver = typeof __KF_VERSION__ !== "undefined" ? __KF_VERSION__ : "0.7.1";
    return {
      ...base,
      version: cluster ? `v${ver}-nightly (Tabernetes)` : `v${ver}-nightly (WASM)`,
      profile: cluster ? "tabernetes-wasm" : "wasm-browser",
      clusterReady: true,
    } as T;
  }

  if (path === "/api/lab/health") {
    return {
      clusterReady: true,
      gatewayCRDs: cluster ? getInstalledGatewayCRDCount() : 3,
      desktopReady: false,
      openerReady: false,
    } as T;
  }

  if (path === "/api/lab/overview" && cluster) {
    return (await getTabernetesOverview(cluster)) as T;
  }

  if (path === "/api/lab/nodes" && cluster) {
    return (await getTabernetesNodes(cluster)) as T;
  }

  if (path === "/api/system/file" && method === "GET") {
    const q = new URLSearchParams(url.split("?")[1] || "");
    const p = q.get("path") || "";
    await pullIfEditedInTabernetes(cluster, p);
    const content = getVfsFile(p);
    if (content === null) throw new Error(`file not found: ${p}`);
    return { path: p, content } as T;
  }

  if (path === "/api/system/file" && method === "PUT") {
    const req = JSON.parse(body || "{}") as { path: string; content: string };
    const res = saveVfsFile(req.path, req.content);
    if (cluster) {
      await writeFileToTabernetes(cluster, req.path, req.content, req.path.includes("/capstone/"));
      lastPushedFiles.set(req.path, req.content);
    }
    return res as T;
  }

  if (path === "/api/system/file/diff") {
    const q = new URLSearchParams(url.split("?")[1] || "");
    return getVfsDiff(q.get("path") || "") as T;
  }

  if (path === "/api/system/diff-summary") {
    return listVfsDiffSummary() as T;
  }

  if (path === "/api/srs/due") {
    return computeClientSRS(loadLocalHistory()) as T;
  }

  if (path === "/api/roadmaps") {
    const { banks } = rawWasmCall<{ banks: BankSummary[] }>(w, "GET", "/api/banks");
    return computeClientRoadmaps(banks || [], loadLocalHistory()) as T;
  }

  if (path === "/api/topology") {
    return getClientTopology() as T;
  }

  if (path === "/api/chaos/inject") {
    const req = JSON.parse(body || "{}") as { fault?: string };
    const f = req.fault || "dns-down";
    const snap = clientChaosInject(f);
    if (cluster) await applyLiveChaosInTabernetes(cluster, f);
    return snap as T;
  }

  if (path === "/api/chaos/heal") {
    const req = JSON.parse(body || "{}") as { fault?: string };
    const f = req.fault || "all";
    const snap = clientChaosHeal(f);
    if (cluster) await healLiveChaosInTabernetes(f);
    return snap as T;
  }

  if (path === "/api/chaos/preset") {
    const req = JSON.parse(body || "{}") as { preset?: "random" | "storm" };
    const snap = clientChaosPreset(req.preset || "random");
    if (cluster) {
      for (const f of snap.activeFault) {
        if (!chaosRestoreOps.has(f)) await applyLiveChaosInTabernetes(cluster, f);
      }
    }
    return snap as T;
  }

  if (path === "/api/chaos/probe") {
    return clientChaosProbe() as T;
  }

  if (path === "/api/clusters/contexts") return wasmClusterContexts() as T;
  if (path === "/api/clusters/use-context") {
    const req = JSON.parse(body || "{}") as { context?: string };
    return wasmUseContext(req.context || "kf-prod-east") as T;
  }
  if (path === "/api/security/events") {
    const sev = new URLSearchParams(url.split("?")[1] || "").get("severity") || "ALL";
    return wasmSecurityEvents(sev) as T;
  }
  if (path === "/api/sprints") return { sprints: WASM_SPRINTS } as T;
  if (path === "/api/sprints/start") {
    const req = JSON.parse(body || "{}") as { id?: string };
    const sp = WASM_SPRINTS.find((x) => x.id === req.id);
    if (!sp) throw new Error("sprint not found");
    clearSeededCache();
    lastCleanedSessionKey = "";
    lastPushedFiles.clear();
    lastResults = null;
    cluster?.terminal?.clear();
    const snap = rawWasmCall<SessionSnapshot>(
      w,
      "POST",
      "/api/session/start",
      JSON.stringify({ bankId: sp.bankId, mode: "sprint", questionIds: sp.questionIds, durationSeconds: sp.minutes * 60 })
    );
    restageVfsForSession(w, snap);
    return { state: snap.state, seed: snap.seed, bankId: snap.bankId } as T;
  }
  if (path === "/api/snapshots" && method === "GET") return wasmListSnapshots() as T;
  if (path === "/api/snapshots/save") {
    const req = JSON.parse(body || "{}") as { label?: string };
    const snap = rawWasmCall<SessionSnapshot>(w, "GET", "/api/session");
    return wasmSaveSnapshot(snap.bankId || "capstone-incidents", snap.seed || "local", req.label || "") as T;
  }
  if (path === "/api/snapshots/restore") {
    const req = JSON.parse(body || "{}") as { id?: string };
    const found = wasmListSnapshots().snapshots.find((s) => s.id === (req.id || ""));
    if (!found) throw new Error("snapshot not found");
    const snap = rawWasmCall<SessionSnapshot>(
      w,
      "POST",
      "/api/session/start",
      JSON.stringify({ bankId: found.bankId, mode: "training", seed: found.seed })
    );
    restageVfsForSession(w, snap);
    return wasmRestoreSnapshot(found.id) as T;
  }
  const delSnap = path.match(/^\/api\/snapshots\/([^/]+)$/);
  if (delSnap && method === "DELETE") {
    wasmDeleteSnapshot(delSnap[1]);
    return undefined as T;
  }
  if (path === "/api/explain/list") return { resources: WASM_SCHEMAS } as T;
  if (path === "/api/banks/import-pack") return wasmValidatePack(JSON.parse(body || "{}")) as T;
  if (path === "/api/warroom/create") {
    const req = JSON.parse(body || "{}") as { title?: string; bankId?: string; fault?: string };
    return wasmWarRoomCreate(req.title || "", req.bankId, req.fault) as T;
  }
  const wrSub = path.match(/^\/api\/warroom\/([^/]+)\/submit$/);
  if (wrSub) {
    const req = JSON.parse(body || "{}") as { handle?: string; scorePct?: number; mttrSec?: number };
    return wasmWarRoomSubmit(wrSub[1], req.handle || "sre-guest", req.scorePct || 0, req.mttrSec || 0) as T;
  }
  const wrGet = path.match(/^\/api\/warroom\/([^/]+)$/);
  if (wrGet) return wasmWarRoomGet(wrGet[1]) as T;

  if (path === "/api/session/start") {
    clearSeededCache();
    lastCleanedSessionKey = "";
    lastPushedFiles.clear();
    lastResults = null;
    cluster?.terminal?.clear();
    const snap = rawWasmCall<SessionSnapshot>(w, method, url, body);
    if (snap.examType === "hands-on" && snap.questions?.length) {
      const stagedFiles: Record<string, string> = {};
      for (const qm of snap.questions) {
        const assets = rawWasmCall<RenderedAssets>(w, "GET", `/api/internal/question-assets/${qm.id}`);
        Object.assign(stagedFiles, extractFilesFromSetup(assets.setup || ""));
      }
      ensureSessionStaged(`${snap.bankId}:${snap.seed}`, stagedFiles, true);
    }
    if (cluster && snap.examType === "hands-on" && snap.questions?.[0]) {
      await ensureSessionClusterClean(cluster, w, snap, true, snap.questions[0].id);
      const assets = rawWasmCall<RenderedAssets>(w, "GET", `/api/internal/question-assets/${snap.questions[0].id}`);
      const r = await runSetupInTabernetes(cluster, assets.id, assets.setup, true, snap.bankId === "capstone-incidents");
      for (const [p, c] of Object.entries(r.filesWritten)) lastPushedFiles.set(p, c);
    }
    return snap as T;
  }

  if (path === "/api/session/focus") {
    const res = rawWasmCall<T>(w, method, url, body);
    if (cluster && body) {
      const req = JSON.parse(body) as { question?: string };
      if (req.question) {
        const snap = rawWasmCall<SessionSnapshot>(w, "GET", "/api/session");
        if (snap.examType === "hands-on") {
          await ensureSessionClusterClean(cluster, w, snap, false, req.question);
          const assets = rawWasmCall<RenderedAssets>(w, "GET", `/api/internal/question-assets/${req.question}`);
          const r = await runSetupInTabernetes(cluster, assets.id, assets.setup, false, snap.bankId === "capstone-incidents");
          for (const [p, c] of Object.entries(r.filesWritten)) lastPushedFiles.set(p, c);
        }
      }
    }
    return res;
  }

  if (path === "/api/lab/seed") {
    const simRes = rawWasmCall<{ seeded: { id: string; ok: boolean; output?: string }[] }>(w, method, url, body);
    if (cluster) {
      const snap = rawWasmCall<SessionSnapshot>(w, "GET", "/api/session");
      if (snap.examType === "hands-on" && snap.questions) {
        await ensureSessionClusterClean(cluster, w, snap, false);
        const seeded: { id: string; ok: boolean; output?: string }[] = [];
        for (const qm of snap.questions) {
          const assets = rawWasmCall<RenderedAssets>(w, "GET", `/api/internal/question-assets/${qm.id}`);
          const r = await runSetupInTabernetes(cluster, assets.id, assets.setup, true, snap.bankId === "capstone-incidents");
          for (const [p, c] of Object.entries(r.filesWritten)) lastPushedFiles.set(p, c);
          seeded.push({ id: qm.id, ok: r.ok, output: r.output });
        }
        return { seeded } as T;
      }
    }
    return simRes as T;
  }

  if (path === "/api/lab/reset") {
    clearSeededCache();
    lastCleanedSessionKey = "";
    lastPushedFiles.clear();
    const simRes = rawWasmCall<{ reset: boolean; seeded: { id: string; ok: boolean }[] }>(w, method, url, body);
    const snap = rawWasmCall<SessionSnapshot>(w, "GET", "/api/session");
    restageVfsForSession(w, snap);
    if (cluster) {
      await ensureSessionClusterClean(cluster, w, snap, true);
      if (snap.examType === "hands-on" && snap.questions?.length) {
        const seeded: { id: string; ok: boolean; output?: string }[] = [];
        for (const qm of snap.questions) {
          const assets = rawWasmCall<RenderedAssets>(w, "GET", `/api/internal/question-assets/${qm.id}`);
          const r = await runSetupInTabernetes(cluster, assets.id, assets.setup, true, snap.bankId === "capstone-incidents");
          for (const [p, c] of Object.entries(r.filesWritten)) lastPushedFiles.set(p, c);
          seeded.push({ id: qm.id, ok: r.ok, output: r.output });
        }
        return { reset: true, seeded } as T;
      }
      return { reset: true, seeded: [] } as T;
    }
    return simRes as T;
  }

  const resetMatch = path.match(/^\/api\/questions\/([^/]+)\/reset$/);
  if (resetMatch) {
    const qid = resetMatch[1];
    const simRes = rawWasmCall<{ id: string; seeded: { id: string; ok: boolean; output?: string }[] }>(w, method, url, body);
    const snap = rawWasmCall<SessionSnapshot>(w, "GET", "/api/session");
    restageVfsForSession(w, snap, qid);
    if (cluster) {
      const assets = rawWasmCall<RenderedAssets>(w, "GET", `/api/internal/question-assets/${qid}`);
      const r = await runSetupInTabernetes(cluster, qid, assets.setup, true, snap.bankId === "capstone-incidents");
      for (const [p, c] of Object.entries(r.filesWritten)) lastPushedFiles.set(p, c);
      return { id: qid, seeded: [{ id: qid, ok: r.ok, output: r.output }] } as T;
    }
    return simRes as T;
  }

  const checkMatch = path.match(/^\/api\/questions\/([^/]+)\/check$/);
  if (checkMatch) {
    const qid = checkMatch[1];
    const snap = rawWasmCall<SessionSnapshot>(w, "GET", "/api/session");
    if (snap.bankId === "capstone-incidents") {
      await syncCapstoneFilesFromTabernetes(cluster, qid);
      return gradeCapstoneQuestion(w, snap, qid) as T;
    }
    if (cluster && snap.examType === "hands-on") {
      const assets = rawWasmCall<RenderedAssets>(w, "GET", `/api/internal/question-assets/${qid}`);
      return (await gradeQuestionOnTabernetes(cluster, assets)) as T;
    }
  }

  if (path === "/api/questions/check-all") {
    return (await gradeAllOnTabernetes(w)) as T;
  }

  if (path === "/api/session/end") {
    const snap = rawWasmCall<SessionSnapshot>(w, "GET", "/api/session");
    if ((cluster || snap.bankId === "capstone-incidents") && snap.examType === "hands-on") {
      const graded = await gradeAllOnTabernetes(w);
      // Mark session ended in WASM engine without duplicating the Tabernetes-graded attempt
      rawWasmCall(w, "POST", "/api/session/end");
      const attempt: Attempt = {
        id: `wasm-${Date.now()}`,
        bankId: graded.bankId,
        certification: graded.certification,
        mode: graded.mode,
        seed: graded.seed,
        date: new Date().toISOString(),
        elapsedSeconds: graded.elapsedSeconds,
        percent: graded.percent,
        passingScore: graded.passingScore,
        passed: graded.passed,
        domains: graded.domains.map((d) => ({ domain: d.domain, earned: d.earned, total: d.total })),
        failedIds: graded.questions.filter((q) => q.verdict !== "correct").map((q) => q.id),
      };
      const existing = loadLocalHistory();
      const next = [attempt, ...existing];
      saveLocalHistory(next);
      rawWasmCall(w, "DELETE", "/api/history");
      rawWasmCall(w, "POST", "/api/history/import", JSON.stringify(next));
      lastResults = graded;
      return graded as T;
    }
    const res = rawWasmCall<Results>(w, method, url, body);
    const hist = rawWasmCall<{ attempts: Attempt[] }>(w, "GET", "/api/history");
    saveLocalHistory(hist.attempts || []);
    lastResults = res;
    return res as T;
  }

  if (path === "/api/results" && lastResults) {
    return lastResults as T;
  }

  if (path === "/api/history" && method === "DELETE") {
    saveLocalHistory([]);
    return rawWasmCall<T>(w, method, url, body);
  }

  if (path === "/api/history/import") {
    const res = rawWasmCall<T>(w, method, url, body);
    const hist = rawWasmCall<{ attempts: Attempt[] }>(w, "GET", "/api/history");
    saveLocalHistory(hist.attempts || []);
    return res;
  }

  return rawWasmCall<T>(w, method, url, body);
}

export async function wasmExec(cmd: string): Promise<{ stdout: string; stderr: string; code: number; cwd: string }> {
  const w = await ensureWasm();
  return JSON.parse(w.exec(cmd)) as { stdout: string; stderr: string; code: number; cwd: string };
}
