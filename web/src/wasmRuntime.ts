import type { Attempt, BankSummary, ChangedFileItem, ChaosDrill, CheckResult, FileDiff, RoadmapTrack, SRSItem, TopologyEdge, TopologyNode, TopologySnapshot } from "./api";
import { md5Hex, sha256Hex } from "./wasmHash";

const VFS_CUR_KEY = "kf.wasm.vfs.cur";
const VFS_BASE_KEY = "kf.wasm.vfs.base";
const STAGED_FOR_KEY = "kf.wasm.vfs.stagedFor";

let chaosActive = new Set<string>();

function readMap(key: string): Record<string, string> {
  try {
    const raw = localStorage.getItem(key);
    return raw ? (JSON.parse(raw) as Record<string, string>) : {};
  } catch {
    return {};
  }
}

function writeMap(key: string, data: Record<string, string>) {
  try {
    localStorage.setItem(key, JSON.stringify(data));
  } catch {
    // ignore storage quota errors
  }
}

export function hashTool(algo: "sha256" | "md5", content: string): string {
  return algo === "sha256" ? sha256Hex(content) : md5Hex(content);
}

/** Parses `cat <<'TAG' > /path` blocks inside setup.sh into virtual FS file entries. */
export function extractFilesFromSetup(setupScript: string): Record<string, string> {
  const out: Record<string, string> = {};
  const lines = setupScript.replace(/\r\n/g, "\n").split("\n");
  for (let i = 0; i < lines.length; i++) {
    const m = lines[i].match(/^cat\s+<<-?\s*['"]?([A-Za-z0-9_]+)['"]?\s*>\s*(\S+)/);
    if (!m) continue;
    const tag = m[1];
    const targetPath = m[2].replace(/^["']|["']$/g, "");
    const buf: string[] = [];
    i++;
    while (i < lines.length && lines[i] !== tag) {
      buf.push(lines[i]);
      i++;
    }
    if (targetPath.startsWith("/")) {
      out[targetPath] = buf.join("\n") + "\n";
    }
  }
  return out;
}

/**
 * Self-healing staging: if the active session key changed or a legacy localStorage session
 * was never staged, stage all files extracted from setup.sh cleanly without clobbering edits
 * during an already-staged session.
 */
export function ensureSessionStaged(sessionKey: string, setupFiles: Record<string, string>, force = false): void {
  const stagedFor = localStorage.getItem(STAGED_FOR_KEY) || "";
  if (!force && stagedFor === sessionKey && Object.keys(readMap(VFS_BASE_KEY)).length > 0) {
    return;
  }
  const copy = { ...setupFiles };
  writeMap(VFS_BASE_KEY, copy);
  writeMap(VFS_CUR_KEY, copy);
  try {
    localStorage.setItem(STAGED_FOR_KEY, sessionKey);
  } catch {
    // ignore
  }
}

export function getVfsFile(path: string): string | null {
  const cur = readMap(VFS_CUR_KEY);
  return Object.prototype.hasOwnProperty.call(cur, path) ? cur[path] : null;
}

function diffLines(initial: string, current: string): { unified: string; added: number; removed: number } {
  if (initial === current) return { unified: "", added: 0, removed: 0 };
  const a = initial ? initial.replace(/\r\n/g, "\n").replace(/\n$/, "").split("\n") : [];
  const b = current ? current.replace(/\r\n/g, "\n").replace(/\n$/, "").split("\n") : [];
  let added = 0;
  let removed = 0;
  const ops: string[] = [];
  const max = Math.max(a.length, b.length);
  for (let i = 0; i < max; i++) {
    if (a[i] === b[i]) {
      if (a[i] !== undefined) ops.push(" " + a[i]);
    } else {
      if (a[i] !== undefined) { ops.push("-" + a[i]); removed++; }
      if (b[i] !== undefined) { ops.push("+" + b[i]); added++; }
    }
  }
  return {
    unified: `@@ -1,${a.length} +1,${b.length} @@\n${ops.join("\n")}\n`,
    added,
    removed,
  };
}

export function getVfsDiff(path: string): FileDiff {
  const base = readMap(VFS_BASE_KEY);
  const cur = readMap(VFS_CUR_KEY);
  const hasBase = Object.prototype.hasOwnProperty.call(base, path);
  const hasCur = Object.prototype.hasOwnProperty.call(cur, path);
  const initial = hasBase ? base[path] : "";
  const current = hasCur ? cur[path] : "";
  let status: FileDiff["status"] = "unchanged";
  if (!hasBase && hasCur) status = "added";
  else if (hasBase && !hasCur) status = "deleted";
  else if (initial !== current) status = "modified";
  const d = diffLines(initial, current);
  return { path, status, initial, current, unified: d.unified, added: d.added, removed: d.removed, hasChange: status !== "unchanged" };
}

export function listVfsDiffSummary(): { rootDir: string; count: number; files: ChangedFileItem[]; all: string[] } {
  const base = readMap(VFS_BASE_KEY);
  const cur = readMap(VFS_CUR_KEY);
  const keys = Array.from(new Set([...Object.keys(base), ...Object.keys(cur)])).sort();
  const files: ChangedFileItem[] = [];
  for (const k of keys) {
    const d = getVfsDiff(k);
    if (d.hasChange) files.push({ path: k, status: d.status, added: d.added, removed: d.removed });
  }
  return { rootDir: "/opt/course", count: files.length, files, all: Object.keys(cur).sort() };
}

export function saveVfsFile(path: string, content: string) {
  const cur = readMap(VFS_CUR_KEY);
  cur[path] = content;
  writeMap(VFS_CUR_KEY, cur);
  const diff = getVfsDiff(path);
  const sum = listVfsDiffSummary();
  return { ok: true, path, diff, count: sum.count, changed: sum.files };
}

export function computeClientSRS(attempts: Attempt[]): { dueCount: number; items: SRSItem[] } {
  const intervals = [1, 3, 7, 14, 30];
  const sorted = [...attempts].sort((a, b) => new Date(a.date).getTime() - new Date(b.date).getTime());
  const map = new Map<string, { bankId: string; qid: string; streak: number; last: Date }>();
  for (const a of sorted) {
    const dt = new Date(a.date);
    const fset = new Set(a.failedIds || []);
    for (const fid of fset) {
      map.set(`${a.bankId}:${fid}`, { bankId: a.bankId, qid: fid, streak: 0, last: dt });
    }
    for (const st of map.values()) {
      if (st.bankId === a.bankId && !fset.has(st.qid) && a.passed && dt > st.last) {
        st.streak++;
        st.last = dt;
      }
    }
  }
  const now = Date.now();
  const items: SRSItem[] = [...map.values()].map((st) => {
    const days = intervals[Math.min(st.streak, intervals.length - 1)];
    const due = new Date(st.last.getTime() + days * 86400 * 1000);
    return {
      bankId: st.bankId,
      questionId: st.qid,
      streak: st.streak,
      intervalDays: days,
      lastSeenAt: st.last.toISOString(),
      dueAt: due.toISOString(),
      dueNow: due.getTime() <= now,
    };
  });
  return { dueCount: items.filter((i) => i.dueNow).length, items };
}

export function computeClientRoadmaps(banks: BankSummary[], attempts: Attempt[]): { tracks: RoadmapTrack[] } {
  const countMap = new Map(banks.map((b) => [b.id, b.poolSize]));
  const bestMap = new Map<string, number>();
  for (const a of attempts) {
    bestMap.set(a.bankId, Math.max(bestMap.get(a.bankId) || 0, a.percent));
  }
  const defs = [
    { id: "foundations", title: "Cloud-Native Foundations", desc: "Master Kubernetes architecture, objects, and security concepts.", level: "Associate", hrs: 12, banks: ["kcna-original", "kcsa-original"], prereqs: [] },
    { id: "developer", title: "Application Developer (CKAD)", desc: "Build, debug, and expose cloud-native apps.", level: "Practitioner", hrs: 18, banks: ["ckad-lite"], prereqs: ["kcna-original"] },
    { id: "admin", title: "Cluster Administrator (CKA)", desc: "Operate, troubleshoot, and recover real clusters.", level: "Professional", hrs: 35, banks: ["cka-lite"], prereqs: ["kcna-original"] },
    { id: "security", title: "Security Specialist (CKS)", desc: "Harden supply chain, RBAC, runtime, and PSA.", level: "Specialist", hrs: 30, banks: ["cks-lab"], prereqs: ["cka-lite", "kcsa-original"] },
    { id: "sre-capstone", title: "Principal SRE Capstone", desc: "Triage 20 chained multi-file SEV-1 outages.", level: "Principal", hrs: 25, banks: ["capstone-incidents"], prereqs: ["cka-lite", "cks-lab"] },
  ];
  return {
    tracks: defs.map((d) => {
      const labCount = d.banks.reduce((s, id) => s + (countMap.get(id) || 0), 0);
      const bestScore = Math.max(0, ...d.banks.map((id) => bestMap.get(id) || 0));
      const avg = Math.round(d.banks.reduce((s, id) => s + (bestMap.get(id) || 0), 0) / d.banks.length);
      return { id: d.id, title: d.title, description: d.desc, level: d.level, estimatedHours: d.hrs, labCount, progressPct: avg, bestScore, ready: avg >= 66, banks: d.banks, prerequisites: d.prereqs };
    }),
  };
}

export function getClientTopology(): TopologySnapshot {
  const st = (...faults: string[]) => (faults.some((f) => chaosActive.has(f)) ? "down" : "up");
  const nodes: TopologyNode[] = [
    { id: "gateway", label: "Gateway / Ingress", role: "edge", status: st("gateway-down"), x: 80, y: 120, detail: "HTTPRoute / TLS :443" },
    { id: "coredns", label: "CoreDNS", role: "dns", status: st("dns-down"), x: 250, y: 45, detail: "kube-dns :53" },
    { id: "apiserver", label: "kube-apiserver", role: "control", status: st("apiserver-down"), x: 250, y: 120, detail: "API :6443" },
    { id: "netpol", label: "NetworkPolicy", role: "policy", status: st("netpol-block"), x: 430, y: 120, detail: "L3/L4 isolation" },
    { id: "workload", label: "App Deployment", role: "app", status: st("scale-zero", "netpol-block"), x: 600, y: 120, detail: "replicas: 2" },
    { id: "etcd", label: "etcd / State", role: "storage", status: st("apiserver-down"), x: 250, y: 195, detail: "Raft :2379" },
    { id: "metrics", label: "Observability", role: "obs", status: st("metrics-drop"), x: 600, y: 195, detail: "Prom / Alerts" },
  ];
  const nodeMap = new Map(nodes.map((n) => [n.id, n]));
  const eSt = (a: string, b: string) => (nodeMap.get(a)?.status === "down" || nodeMap.get(b)?.status === "down" ? "down" : "up");
  const edges: TopologyEdge[] = [
    { from: "gateway", to: "apiserver", label: "route", status: eSt("gateway", "apiserver") },
    { from: "apiserver", to: "coredns", label: "dns", status: eSt("apiserver", "coredns") },
    { from: "apiserver", to: "etcd", label: "tls", status: eSt("apiserver", "etcd") },
    { from: "apiserver", to: "netpol", label: "policy", status: eSt("apiserver", "netpol") },
    { from: "netpol", to: "workload", label: "tcp", status: eSt("netpol", "workload") },
    { from: "workload", to: "metrics", label: "scrape", status: eSt("workload", "metrics") },
  ];
  const drills: ChaosDrill[] = [
    { id: "dns-down", title: "Break CoreDNS Loop", target: "coredns", active: chaosActive.has("dns-down"), hint: "CoreDNS forwards to loopback." },
    { id: "gateway-down", title: "Break Gateway HTTPRoute", target: "gateway", active: chaosActive.has("gateway-down"), hint: "Edge traffic returns HTTP 503." },
    { id: "netpol-block", title: "Blackhole NetworkPolicy", target: "netpol", active: chaosActive.has("netpol-block"), hint: "Ingress blocks frontend pods." },
    { id: "scale-zero", title: "Scale Workload to 0", target: "workload", active: chaosActive.has("scale-zero"), hint: "Endpoints dropped to zero." },
    { id: "apiserver-down", title: "Degrade Control Plane", target: "apiserver", active: chaosActive.has("apiserver-down"), hint: "Simulated etcd flag mismatch." },
    { id: "metrics-drop", title: "Drop Metrics Pipeline", target: "metrics", active: chaosActive.has("metrics-drop"), hint: "Alerts routed to null-drop." },
  ];
  return { nodes, edges, drills, activeFault: Array.from(chaosActive).sort() };
}

export function clientChaosInject(fault: string): TopologySnapshot {
  chaosActive.add(fault);
  return getClientTopology();
}

export function clientChaosHeal(fault = "all"): TopologySnapshot {
  if (!fault || fault === "all") chaosActive = new Set();
  else chaosActive.delete(fault);
  return getClientTopology();
}

/** Client-side evaluator for capstone behavioral checks against virtual FS. */
export function evaluateVfsCheck(c: {
  id: string; desc: string; kind: string; points: number;
  path?: string; regex?: string; key?: string; section?: string;
  equals?: string; contains?: string; absent?: boolean; minLines?: number; why?: string;
}): CheckResult | null {
  if (!["regex_match", "json_key", "yaml_key", "ini_value", "systemd_directive", "file_contains"].includes(c.kind)) {
    return null;
  }
  const content = c.path ? getVfsFile(c.path) : null;
  if (content === null) {
    return { id: c.id, desc: c.desc, kind: c.kind, points: c.points, earned: 0, passed: false, message: `file not found: ${c.path}`, why: c.why };
  }
  if (c.minLines && c.minLines > 0) {
    const cnt = content.split("\n").filter((l) => l.trim() !== "").length;
    if (cnt < c.minLines) {
      return { id: c.id, desc: c.desc, kind: c.kind, points: c.points, earned: 0, passed: false, message: `only ${cnt} non-empty lines (need >= ${c.minLines})`, why: c.why };
    }
  }
  if (c.kind === "regex_match" && c.regex) {
    // Strip (?s) prefix into JS 's' flag
    let pat = c.regex;
    let flags = "";
    if (pat.startsWith("(?s)")) { pat = pat.slice(4); flags = "s"; }
    const hit = new RegExp(pat, flags).test(content);
    const passed = c.absent ? !hit : hit;
    return { id: c.id, desc: c.desc, kind: c.kind, points: c.points, earned: passed ? c.points : 0, passed, message: passed ? "matched" : "pattern check failed", why: c.why };
  }
  if (c.kind === "file_contains") {
    const hit = !c.contains || content.includes(c.contains);
    const passed = c.absent ? !hit : hit;
    return { id: c.id, desc: c.desc, kind: c.kind, points: c.points, earned: passed ? c.points : 0, passed, message: passed ? "matched" : "content mismatch", why: c.why };
  }
  if (c.kind === "json_key" && c.key) {
    try {
      let cur: unknown = JSON.parse(content);
      for (const p of c.key.split(".")) {
        if (cur && typeof cur === "object") cur = (cur as Record<string, unknown>)[p];
        else { cur = undefined; break; }
      }
      const val = cur === undefined ? "" : String(cur);
      const hit = c.equals ? val === c.equals : c.contains ? val.includes(c.contains) : cur !== undefined;
      const passed = c.absent ? !hit : hit;
      return { id: c.id, desc: c.desc, kind: c.kind, points: c.points, earned: passed ? c.points : 0, passed, actual: val, expect: c.equals || c.contains, message: passed ? "matched" : `got ${val}`, why: c.why };
    } catch {
      return { id: c.id, desc: c.desc, kind: c.kind, points: c.points, earned: 0, passed: false, message: "invalid JSON", why: c.why };
    }
  }
  if (c.kind === "ini_value" || c.kind === "systemd_directive") {
    let sec = "";
    let val: string | undefined;
    for (const raw of content.split("\n")) {
      const ln = raw.trim();
      if (ln.startsWith("[") && ln.endsWith("]")) { sec = ln.slice(1, -1).trim(); continue; }
      if (c.section && sec !== c.section) continue;
      const eq = ln.indexOf("=");
      if (eq > 0 && ln.slice(0, eq).trim() === c.key) { val = ln.slice(eq + 1).trim(); break; }
    }
    const hit = val !== undefined && (c.equals ? val === c.equals : c.contains ? val.includes(c.contains) : true);
    const passed = c.absent ? !hit : hit;
    return { id: c.id, desc: c.desc, kind: c.kind, points: c.points, earned: passed ? c.points : 0, passed, actual: val, expect: c.equals || c.contains, message: passed ? "matched" : `got ${val ?? "missing"}`, why: c.why };
  }
  // yaml_key leaf fallback matching `key: val` cleanly inside staged YAML
  const leaf = (c.key || "").split(".").pop() || "";
  const esc = leaf.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
  const rx = new RegExp(`(?:^|\\n)\\s*(?:-\\s*)?${esc}:\\s*["']?([^"'\\n#]+)["']?`, "m");
  const m = content.match(rx);
  const val = m ? m[1].trim() : "";
  const hit = m !== null && (c.equals ? val === c.equals : c.contains ? val.includes(c.contains) : true);
  const passed = c.absent ? !hit : hit;
  return { id: c.id, desc: c.desc, kind: c.kind, points: c.points, earned: passed ? c.points : 0, passed, actual: val, expect: c.equals || c.contains, message: passed ? "matched" : `got ${val || "missing"}`, why: c.why };
}
