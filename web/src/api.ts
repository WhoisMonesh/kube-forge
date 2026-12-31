import { isWasmMode, wasmCall } from "./wasmBridge";

export interface BankSummary {
  id: string;
  title: string;
  certification: string;
  description?: string;
  examType: "hands-on" | "mcq";
  durationSeconds: number;
  masterySeconds: number;
  passingScore: number;
  kubernetesVersion?: string;
  poolSize: number;
  examLength: number;
  provider: string;
  addons?: string[];
  parameterized: boolean;
  domains: string[];
  domainWeights?: Record<string, number>;
  poolDigest: string;
}

export interface QuestionMeta {
  id: string;
  title: string;
  domain: string;
  weight: number;
  targetSeconds?: number;
  multi?: boolean;
  params?: Record<string, string>;
  hintCount: number;
}

export interface SessionSnapshot {
  state: "idle" | "running" | "ended";
  bankId?: string;
  bankTitle?: string;
  certification?: string;
  examType?: "hands-on" | "mcq";
  mode?: "training" | "mastery" | "exam" | "sprint";
  seed?: string;
  retryOfSeed?: string;
  startedAt?: string;
  durationSeconds: number;
  remainingSeconds?: number;
  expired?: boolean;
  answers?: Record<string, number[]>;
  questions?: QuestionMeta[];
  helpAllowed?: boolean;
  gradesPerTask?: boolean;
}

export interface QuestionDetail {
  id: string;
  title: string;
  domain: string;
  weight: number;
  markdown: string;
  params?: Record<string, string>;
  options?: string[];
  multi?: boolean;
  docs?: { label: string; url: string }[];
}

export interface CheckResult {
  id: string;
  desc: string;
  kind: string;
  points: number;
  earned: number;
  passed: boolean;
  message: string;
  actual?: string;
  expect?: string;
  why?: string;
}

export interface QuestionResult {
  id: string;
  title: string;
  domain: string;
  earned: number;
  total: number;
  verdict: "correct" | "partial" | "failed";
  checks?: CheckResult[];
  solution?: string;
  selected?: number[];
  correct?: number[];
  options?: string[];
  timeSpentSeconds?: number;
}

export interface Results {
  bankId: string;
  certification: string;
  mode: string;
  seed: string;
  earned: number;
  total: number;
  percent: number;
  pointsPercent?: number;
  passingScore: number;
  passed: boolean;
  durationMs: number;
  elapsedSeconds: number;
  questions: QuestionResult[];
  domains: { domain: string; earned: number; total: number; weightPct: number; questionCount: number }[];
  levels?: { level: string; earned: number; total: number; questionCount: number }[];
}

export interface Attempt {
  id: string;
  bankId: string;
  certification: string;
  mode: string;
  seed: string;
  date: string;
  elapsedSeconds: number;
  percent: number;
  passingScore: number;
  passed: boolean;
  domains?: { domain: string; earned: number; total: number }[];
  failedIds?: string[];
}

async function req<T>(url: string, init?: RequestInit): Promise<T> {
  if (isWasmMode()) {
    const method = (init?.method || "GET").toUpperCase();
    const body = typeof init?.body === "string" ? init.body : undefined;
    return wasmCall<T>(method, url, body);
  }
  const res = await fetch(url, init);
  if (!res.ok) {
    const body = await res.json().catch(() => ({ error: res.statusText }));
    throw new Error(body.error || res.statusText);
  }
  if (res.status === 204) return undefined as T;
  return res.json();
}

export interface SystemInfo {
  os: string;
  arch: string;
  cpus: number;
  hostRamMB: number;
  processAllocMB: number;
  dockerVersion?: string;
  dockerRamMB: number;
  orbstackLimitMB: number;
  totalQuestions: number;
  profile: string;
}

export interface AppInfo {
  name: string;
  version: string;
  commit?: string;
  channel?: string;
  profile: string;
  gradeWorkers: number;
  desktopEnabled: boolean;
  proxyAddr?: string;
  clusterReady: boolean;
  updateAvailable?: boolean;
}

export interface UpdateChangeEntry {
  sha: string;
  title: string;
  author?: string;
  date?: string;
  url?: string;
  kind?: "fix" | "feat" | "perf" | "docs" | "test" | "chore" | string;
}

export interface UpdateStatus {
  repo: string;
  channel: string;
  branch: string;
  mode: "local-go" | "docker" | "apple" | "standalone" | "wasm" | string;
  currentVersion: string;
  currentCommit: string;
  builtAt?: string;
  latestVersion: string;
  latestCommit: string;
  latestTitle?: string;
  releaseUrl?: string;
  compareUrl?: string;
  updateAvailable: boolean;
  updateReason?: "release" | "commit" | "preview" | string;
  canDirectApply: boolean;
  canSelfUpdate?: boolean;
  applyMethod: "git-hot-reload" | "cli-update" | "reload-banks" | "wasm-reload" | string;
  manualCommand: string;
  changelog?: UpdateChangeEntry[];
  lastCheckedAt?: string;
  dismissedCommit?: string;
  state: "idle" | "checking" | "updating" | "updated" | "restart-required" | "error" | string;
  step?: string;
  log?: string[];
  error?: string;
  checkError?: string;
}

export interface LabHealth {
  clusterReady: boolean;
  gatewayCRDs: number;
  desktopReady: boolean;
  openerReady: boolean;
  proxyAddr?: string;
}

export interface LabOverview {
  ready: boolean;
  pods: { namespace: string; name: string; status: string; ready: string }[];
  services: { namespace: string; name: string; type: string; clusterIP: string; ports: string }[];
  pvcs?: { namespace: string; name: string; status: string; capacity: string; request: string; accessModes: string }[];
  events: { namespace: string; reason: string; object: string; message: string }[];
}

export interface LabNodes {
  ready: boolean;
  nodes: { name: string; status: string; version: string; arch: string; cpu: string; memory: string }[];
}

export interface PodLogs {
  ns: string;
  pod: string;
  logs: string;
  error?: string;
}

export interface ProxyStats {
  available: boolean;
  allowed: number;
  blocked: number;
  recent: { time: string; method: string; host: string; path?: string; allowed: boolean }[];
}

export interface BankReadiness {
  bankId: string;
  certification: string;
  attempts: number;
  passedCount: number;
  bestPercent: number;
  recentAvg: number;
  passingScore: number;
  ready: boolean;
  trendDelta: number;
}

export interface Analytics {
  totalAttempts: number;
  passRate: number;
  currentStreak: number;
  bestStreak: number;
  trend: { id: string; bankId: string; certification: string; date: string; percent: number; passed: boolean }[];
  byBank: BankReadiness[];
  weakestDomain?: string;
  weakestPct: number;
  recommendBank?: string;
}

export interface FileDiff {
  path: string;
  status: "unchanged" | "modified" | "added" | "deleted" | string;
  initial: string;
  current: string;
  unified: string;
  added: number;
  removed: number;
  hasChange: boolean;
}

export interface ChangedFileItem {
  path: string;
  status: string;
  added: number;
  removed: number;
}

export interface DiffSummary {
  rootDir: string;
  count: number;
  files: ChangedFileItem[];
  all: string[];
}

export interface SRSItem {
  bankId: string;
  questionId: string;
  streak: number;
  intervalDays: number;
  lastSeenAt: string;
  dueAt: string;
  dueNow: boolean;
}

export interface RoadmapTrack {
  id: string;
  title: string;
  description: string;
  level: string;
  estimatedHours: number;
  labCount: number;
  progressPct: number;
  bestScore: number;
  ready: boolean;
  banks: string[];
  prerequisites: string[];
}

export interface TopologyNode {
  id: string;
  label: string;
  role: string;
  status: "up" | "degraded" | "down" | string;
  x: number;
  y: number;
  detail: string;
  namespace?: string;
  kind?: string;
  latencyMs?: number;
  errorRatePct?: number;
  rps?: number;
  diagCommands?: string[];
  rootCauses?: string[];
  relatedLab?: string;
}

export interface TopologyEdge {
  from: string;
  to: string;
  label: string;
  status: "up" | "degraded" | "down" | string;
  latencyMs?: number;
  rps?: number;
  packetLossPct?: number;
}

export interface ChaosDrill {
  id: string;
  title: string;
  target: string;
  category?: string;
  severity?: "SEV-1" | "SEV-2" | string;
  active: boolean;
  hint: string;
  blastRadius?: string[];
  remediationCmd?: string;
  relatedLab?: string;
  mttrTargetSec?: number;
}

export interface ChaosEvent {
  time: string;
  kind: string;
  severity: "info" | "warn" | "error" | "ok" | string;
  message: string;
}

export interface TopologySummary {
  healthyNodes: number;
  degradedNodes: number;
  downNodes: number;
  totalNodes: number;
  avgLatencyMs: number;
  errorRatePct: number;
  activeCount: number;
  clusterLive: boolean;
  incidentSince?: string;
}

export interface ProbeHop {
  node: string;
  label: string;
  status: "ok" | "slow" | "failed" | "skipped" | string;
  latencyMs: number;
  detail: string;
}

export interface ProbeResult {
  ok: boolean;
  httpCode: number;
  totalMs: number;
  summary: string;
  checkedAt: string;
  hops: ProbeHop[];
}

export interface TopologySnapshot {
  nodes: TopologyNode[];
  edges: TopologyEdge[];
  drills: ChaosDrill[];
  activeFault: string[];
  summary?: TopologySummary;
  events?: ChaosEvent[];
}

export interface BankDetail {
  id: string;
  title: string;
  hasTips: boolean;
  tips?: string;
}

export const api = {
  info: () => req<AppInfo>("/api/info"),
  system: () => req<SystemInfo>("/api/system"),
  labHealth: () => req<LabHealth>("/api/lab/health"),
  labOverview: () => req<LabOverview>("/api/lab/overview"),
  labNodes: () => req<LabNodes>("/api/lab/nodes"),
  podLogs: (ns: string, pod: string, tail = 80) =>
    req<PodLogs>(`/api/lab/pod-logs?ns=${encodeURIComponent(ns)}&pod=${encodeURIComponent(pod)}&tail=${tail}`),
  proxyStats: () => req<ProxyStats>("/api/lab/proxy-stats"),
  analytics: () => req<Analytics>("/api/analytics"),
  bankDetail: (id: string) => req<BankDetail>(`/api/banks/${id}`),
  seedLab: () => req<{ seeded: { id: string; ok: boolean; output?: string }[] }>("/api/lab/seed", { method: "POST" }),
  resetLab: () => req<{ reset: boolean; seeded: { id: string; ok: boolean }[] }>("/api/lab/reset", { method: "POST" }),
  resetOne: (id: string) =>
    req<{ id: string; seeded: { id: string; ok: boolean; output?: string }[] }>(`/api/questions/${id}/reset`, {
      method: "POST",
    }),
  openDoc: (url: string) =>
    req<void>("/api/docs/open", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ url }),
    }),
  banks: () => req<{ banks: BankSummary[] }>("/api/banks"),
  session: () => req<SessionSnapshot>("/api/session"),
  start: (
    bankId: string,
    mode: string,
    seed: string,
    domains: string[],
    adaptiveWeak: boolean,
    opts?: { questionIds?: string[]; retryOfSeed?: string }
  ) =>
    req<SessionSnapshot>("/api/session/start", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        bankId,
        mode,
        seed: seed || undefined,
        domains: domains.length > 0 ? domains : undefined,
        adaptiveWeak,
        questionIds: opts?.questionIds && opts.questionIds.length > 0 ? opts.questionIds : undefined,
        retryOfSeed: opts?.retryOfSeed || undefined,
      }),
    }),
  end: () => req<Results>("/api/session/end", { method: "POST" }),
  reset: () => req<void>("/api/session", { method: "DELETE" }),
  focus: (question: string) =>
    req("/api/session/focus", {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ question }),
    }),
  question: (id: string) => req<QuestionDetail>(`/api/questions/${id}`),
  hint: (id: string, tier: number) =>
    req<{ markdown: string; tier: number; total: number }>(`/api/questions/${id}/hints/${tier}`),
  solution: (id: string) => req<{ markdown: string }>(`/api/questions/${id}/solution`),
  answer: (id: string, selected: number[]) =>
    req(`/api/questions/${id}/answer`, {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ selected }),
    }),
  checkOne: (id: string) => req<QuestionResult>(`/api/questions/${id}/check`, { method: "POST" }),
  checkAll: () => req<Results>("/api/questions/check-all", { method: "POST" }),
  results: () => req<Results>("/api/results"),
  history: () => req<{ attempts: Attempt[] }>("/api/history"),
  importHistory: (attempts: Attempt[]) =>
    req<{ added: number }>("/api/history/import", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(attempts),
    }),
  clearHistory: () => req<void>("/api/history", { method: "DELETE" }),
  updateStatus: (force = false) =>
    req<UpdateStatus>(`/api/update/status${force ? "?force=1" : ""}`, { cache: "no-store" }),
  updateApply: () => req<UpdateStatus>("/api/update/apply", { method: "POST" }),
  updateReloadBanks: () =>
    req<{ bankCount: number; totalQuestions: number }>("/api/update/reload-banks", { method: "POST" }),
  updateDismiss: (commit: string) =>
    req<UpdateStatus>("/api/update/dismiss", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ commit }),
    }),
  systemFile: (path: string) =>
    req<{ path: string; content: string }>(`/api/system/file?path=${encodeURIComponent(path)}`, { cache: "no-store" }),
  systemFileDiff: (path: string) =>
    req<FileDiff>(`/api/system/file/diff?path=${encodeURIComponent(path)}`, { cache: "no-store" }),
  systemDiffSummary: () =>
    req<DiffSummary>("/api/system/diff-summary", { cache: "no-store" }),
  systemFileSave: (path: string, content: string) =>
    req<{ ok: boolean; path: string; diff: FileDiff; count: number; changed: ChangedFileItem[] }>("/api/system/file", {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ path, content }),
    }),
  srsDue: () => req<{ dueCount: number; items: SRSItem[] }>("/api/srs/due", { cache: "no-store" }),
  roadmaps: () => req<{ tracks: RoadmapTrack[] }>("/api/roadmaps", { cache: "no-store" }),
  topology: () => req<TopologySnapshot>("/api/topology", { cache: "no-store" }),
  chaosInject: (fault: string) =>
    req<TopologySnapshot>("/api/chaos/inject", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ fault }),
    }),
  chaosHeal: (fault = "all") =>
    req<TopologySnapshot>("/api/chaos/heal", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ fault }),
    }),
  chaosPreset: (preset: "random" | "storm") =>
    req<TopologySnapshot>("/api/chaos/preset", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ preset }),
    }),
  chaosProbe: () =>
    req<ProbeResult>("/api/chaos/probe", {
      method: "POST",
    }),
  clusterContexts: () =>
    req<{ active: string; contexts: { name: string; cluster: string; namespace: string; region: string; version: string; role: string; active: boolean; live: boolean }[] }>("/api/clusters/contexts", { cache: "no-store" }),
  useClusterContext: (context: string) =>
    req<{ ok: boolean; active: string; contexts: { name: string; cluster: string; namespace: string; region: string; version: string; role: string; active: boolean; live: boolean }[] }>("/api/clusters/use-context", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ context }),
    }),
  securityEvents: (severity = "ALL") =>
    req<{ events: { id: string; time: string; source: string; severity: string; rule: string; namespace: string; resource: string; user: string; message: string }[]; count: number }>(`/api/security/events?severity=${encodeURIComponent(severity)}`, { cache: "no-store" }),
  sprints: () =>
    req<{ sprints: { id: string; title: string; description: string; bankId: string; minutes: number; questionIds: string[]; difficulty: string }[] }>("/api/sprints", { cache: "no-store" }),
  startSprint: (id: string) =>
    req<{ state: string; seed: string; bankId: string }>("/api/sprints/start", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ id }),
    }),
  snapshots: () =>
    req<{ snapshots: { id: string; label: string; createdAt: string; bankId: string; seed: string; fileCount: number }[] }>("/api/snapshots", { cache: "no-store" }),
  saveSnapshot: (label: string) =>
    req<{ ok: boolean; id: string; label: string; fileCount: number }>("/api/snapshots/save", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ label }),
    }),
  restoreSnapshot: (id: string) =>
    req<{ ok: boolean; id: string; bankId: string; seed: string }>("/api/snapshots/restore", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ id }),
    }),
  deleteSnapshot: (id: string) =>
    req<void>(`/api/snapshots/${encodeURIComponent(id)}`, { method: "DELETE" }),
  explainList: () =>
    req<{ resources: { resource: string; apiVersion: string; kind: string; summary: string; fields: string[]; example: string }[] }>("/api/explain/list", { cache: "no-store" }),
  importBankPack: (payload: unknown) =>
    req<{ ok: boolean; validated: boolean; bankId: string; questions: number; message: string }>("/api/banks/import-pack", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    }),
  warRoomCreate: (title: string, bankId = "capstone-incidents", fault = "storm") =>
    req<{ code: string; title: string; bankId: string; seed: string; fault: string; createdAt: string; leaderboard: { handle: string; scorePct: number; mttrSec: number; submittedAt: string }[] }>("/api/warroom/create", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ title, bankId, fault }),
    }),
  warRoomGet: (code: string) =>
    req<{ code: string; title: string; bankId: string; seed: string; fault: string; createdAt: string; leaderboard: { handle: string; scorePct: number; mttrSec: number; submittedAt: string }[] }>(`/api/warroom/${encodeURIComponent(code)}`, { cache: "no-store" }),
  warRoomSubmit: (code: string, handle: string, scorePct: number, mttrSec: number) =>
    req<{ code: string; title: string; bankId: string; seed: string; fault: string; createdAt: string; leaderboard: { handle: string; scorePct: number; mttrSec: number; submittedAt: string }[] }>(`/api/warroom/${encodeURIComponent(code)}/submit`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ handle, scorePct, mttrSec }),
    }),
};
