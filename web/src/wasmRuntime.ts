import type { Attempt, BankSummary, ChangedFileItem, ChaosDrill, ChaosEvent, CheckResult, FileDiff, ProbeHop, ProbeResult, RoadmapTrack, SRSItem, TopologyEdge, TopologyNode, TopologySnapshot, TopologySummary } from "./api";
import { md5Hex, sha256Hex } from "./wasmHash";

const VFS_CUR_KEY = "kf.wasm.vfs.cur";
const VFS_BASE_KEY = "kf.wasm.vfs.base";
const STAGED_FOR_KEY = "kf.wasm.vfs.stagedFor";

let chaosActive = new Set<string>();
let chaosSince = "";
let chaosEvents: ChaosEvent[] = [];

function pushChaosEvent(kind: string, severity: ChaosEvent["severity"], message: string) {
  const time = new Date().toISOString().slice(11, 19);
  chaosEvents = [{ time, kind, severity, message }, ...chaosEvents].slice(0, 30);
}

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
    if (a.mode === "sprint") continue;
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
  const has = (f: string) => chaosActive.has(f);
  const resolveNode = (id: string) => {
    let status: "up" | "degraded" | "down" = "up";
    let latencyMs = 4;
    let errorRatePct = 0.0;
    let rps = 420;
    const rootCauses: string[] = [];
    const worst = (n: "up" | "degraded" | "down") => {
      if (n === "down" || (n === "degraded" && status === "up")) status = n;
    };
    switch (id) {
      case "gateway":
        latencyMs = 6; rps = 480;
        if (has("gateway-down")) { worst("down"); latencyMs = 5000; errorRatePct = 100; rps = 0; rootCauses.push("HTTPRoute detached from prod-gw; TLS listener degraded"); }
        else if (has("apiserver-down") || has("scale-zero") || has("oom-crash")) { worst("degraded"); latencyMs = 420; errorRatePct = 48; rootCauses.push("Upstream backend returning HTTP 502/503"); }
        break;
      case "coredns":
        latencyMs = 3; rps = 910;
        if (has("dns-down")) { worst("down"); latencyMs = 3000; errorRatePct = 100; rps = 0; rootCauses.push("Forwarder loop to 127.0.0.1 causing SERVFAIL/timeout"); }
        else if (has("apiserver-down")) { worst("degraded"); latencyMs = 180; errorRatePct = 12.5; rootCauses.push("Service watch cache stale due to API server outage"); }
        break;
      case "apiserver":
        latencyMs = 8; rps = 650;
        if (has("apiserver-down")) { worst("down"); latencyMs = 4500; errorRatePct = 100; rps = 0; rootCauses.push("Static pod flags / etcd TLS endpoint mismatch"); }
        else if (has("etcd-pvc")) { worst("degraded"); latencyMs = 340; errorRatePct = 22; rootCauses.push("Persistent storage latency spiking Raft fsync"); }
        break;
      case "etcd":
        latencyMs = 2; rps = 1200;
        if (has("apiserver-down")) { worst("down"); latencyMs = 5000; errorRatePct = 100; rps = 0; rootCauses.push("Quorum unreachable on :2379"); }
        else if (has("etcd-pvc")) { worst("degraded"); latencyMs = 290; errorRatePct = 18; rootCauses.push("PVC Pending / slow StorageClass binding"); }
        break;
      case "netpol":
        latencyMs = 1; rps = 480;
        if (has("netpol-block")) { worst("down"); latencyMs = 2000; errorRatePct = 100; rps = 0; rootCauses.push("Ingress selector blackholing frontend tier TCP traffic"); }
        else if (has("dns-down")) { worst("degraded"); latencyMs = 120; errorRatePct = 14; rootCauses.push("Namespace selector resolution delayed by DNS outage"); }
        break;
      case "workload":
        latencyMs = 12; rps = 480;
        if (has("scale-zero")) { worst("down"); latencyMs = 0; errorRatePct = 100; rps = 0; rootCauses.push("Deployment scaled to 0/2 ready replicas"); }
        else if (has("oom-crash")) { worst("down"); latencyMs = 1850; errorRatePct = 94; rps = 18; rootCauses.push("Container OOMKilled (16Mi limit) in CrashLoopBackOff"); }
        else if (has("netpol-block") || has("gateway-down")) { worst("degraded"); latencyMs = 850; errorRatePct = 62; rps = 60; rootCauses.push("Traffic dropped before reaching healthy pods"); }
        else if (has("dns-down")) { worst("degraded"); latencyMs = 620; errorRatePct = 38; rootCauses.push("Upstream DNS lookups timing out"); }
        break;
      case "metrics":
        latencyMs = 5; rps = 160;
        if (has("metrics-drop")) { worst("down"); latencyMs = 0; errorRatePct = 100; rps = 0; rootCauses.push("Prometheus scraping /broken-metrics; Alertmanager routed to null-drop"); }
        else if (has("scale-zero") || has("oom-crash") || has("netpol-block") || has("apiserver-down")) { worst("degraded"); latencyMs = 240; errorRatePct = 28; rootCauses.push("Target scrape endpoints unreachable or partial"); }
        break;
    }
    return { status, latencyMs, errorRatePct, rps, rootCauses };
  };

  const makeNode = (id: string, label: string, role: string, x: number, y: number, detail: string, namespace: string, kind: string, relatedLab: string, diagCommands: string[]): TopologyNode => ({
    id, label, role, x, y, detail, namespace, kind, relatedLab, diagCommands, ...resolveNode(id),
  });

  const nodes: TopologyNode[] = [
    makeNode("gateway", "Gateway / Ingress", "edge", 92, 130, "HTTPRoute / TLS :443", "edge-ingress", "Gateway", "cap02",
      ["kubectl get gateway,httproute -A", "kubectl describe httproute -n edge-ingress"]),
    makeNode("coredns", "CoreDNS", "dns", 272, 46, "kube-dns :53", "kube-system", "Deployment", "cap03",
      ["kubectl get cm coredns -n kube-system -o yaml", "kubectl logs -n kube-system -l k8s-app=kube-dns --tail=30"]),
    makeNode("apiserver", "kube-apiserver", "control", 272, 130, "API :6443", "kube-system", "StaticPod", "cap05",
      ["kubectl get --raw=/readyz?verbose", "kubectl get nodes -o wide"]),
    makeNode("etcd", "etcd / Storage", "storage", 272, 214, "Raft :2379 · PVC", "kube-system", "StatefulStore", "cap07",
      ["kubectl get pvc,pv,storageclass -A", "ETCDCTL_API=3 etcdctl endpoint health"]),
    makeNode("netpol", "NetworkPolicy", "policy", 456, 130, "L3/L4 isolation", "api-tier", "NetworkPolicy", "cap04",
      ["kubectl get networkpolicy -A -o yaml", "kubectl describe netpol -n api-tier"]),
    makeNode("workload", "App Deployment", "app", 636, 130, "replicas: 2/2", "sev1-checkout", "Deployment", "cap01",
      ["kubectl get pods,endpoints -n sev1-checkout", "kubectl describe deploy -n sev1-checkout"]),
    makeNode("metrics", "Observability", "obs", 636, 214, "Prom / Alertmanager", "observability", "Pipeline", "cap19",
      ["kubectl get servicemonitors,pods -n observability", "kubectl top pods -A"]),
  ];

  const nodeMap = new Map(nodes.map((n) => [n.id, n]));
  const makeEdge = (from: string, to: string, label: string): TopologyEdge => {
    const a = nodeMap.get(from)!;
    const b = nodeMap.get(to)!;
    let status: "up" | "degraded" | "down" = "up";
    let packetLossPct = 0;
    if (a.status === "down" || b.status === "down") { status = "down"; packetLossPct = 100; }
    else if (a.status === "degraded" || b.status === "degraded") { status = "degraded"; packetLossPct = 24.5; }
    return {
      from, to, label, status,
      latencyMs: Math.round(((a.latencyMs || 0) + (b.latencyMs || 0)) / 2),
      rps: Math.min(a.rps || 0, b.rps || 0),
      packetLossPct,
    };
  };

  const edges: TopologyEdge[] = [
    makeEdge("gateway", "apiserver", "route"),
    makeEdge("apiserver", "coredns", "dns"),
    makeEdge("apiserver", "etcd", "raft/tls"),
    makeEdge("apiserver", "netpol", "policy"),
    makeEdge("netpol", "workload", "tcp"),
    makeEdge("workload", "metrics", "scrape"),
  ];

  const drills: ChaosDrill[] = [
    { id: "dns-down", title: "CoreDNS Forward Loop", target: "coredns", category: "Networking", severity: "SEV-1", active: has("dns-down"), hint: "CoreDNS forwards to 127.0.0.1 — all cluster DNS queries time out.", blastRadius: ["coredns", "netpol", "workload"], remediationCmd: "kubectl edit cm coredns -n kube-system && kubectl rollout restart deploy/coredns -n kube-system", relatedLab: "cap03", mttrTargetSec: 180 },
    { id: "gateway-down", title: "Gateway HTTPRoute Detach", target: "gateway", category: "Networking", severity: "SEV-1", active: has("gateway-down"), hint: "External TLS requests return HTTP 503 due to broken parentRef/port.", blastRadius: ["gateway", "workload"], remediationCmd: "kubectl patch httproute -n edge-ingress --type=merge -p '{\"spec\":{\"parentRefs\":[{\"name\":\"prod-gw\"}]}}'", relatedLab: "cap02", mttrTargetSec: 180 },
    { id: "netpol-block", title: "NetworkPolicy Blackhole", target: "netpol", category: "Security", severity: "SEV-1", active: has("netpol-block"), hint: "Ingress selector blocks frontend pods from reaching backend TCP port.", blastRadius: ["netpol", "workload", "metrics"], remediationCmd: "kubectl describe netpol -n api-tier && kubectl apply -f allow-frontend.yaml", relatedLab: "cap04", mttrTargetSec: 240 },
    { id: "scale-zero", title: "Deployment Scaled to 0", target: "workload", category: "Workloads", severity: "SEV-2", active: has("scale-zero"), hint: "Workload replicas dropped to zero causing empty Endpoints.", blastRadius: ["workload", "gateway", "metrics"], remediationCmd: "kubectl scale deploy -n sev1-checkout --replicas=2", relatedLab: "cap01", mttrTargetSec: 90 },
    { id: "oom-crash", title: "OOMKilled CrashLoopBackOff", target: "workload", category: "Workloads", severity: "SEV-1", active: has("oom-crash"), hint: "Container memory limit dropped to 16Mi — restarts climbing rapidly.", blastRadius: ["workload", "gateway", "metrics"], remediationCmd: "kubectl set resources deploy -n sev1-checkout --limits=memory=256Mi", relatedLab: "cap17", mttrTargetSec: 180 },
    { id: "apiserver-down", title: "Control Plane / etcd Loss", target: "apiserver", category: "Control Plane", severity: "SEV-1", active: has("apiserver-down"), hint: "Static pod points at dead etcd port — API server unreachable.", blastRadius: ["apiserver", "etcd", "coredns", "workload", "metrics"], remediationCmd: "sed -i.bak 's/2399/2379/' /etc/kubernetes/manifests/kube-apiserver.yaml", relatedLab: "cap05", mttrTargetSec: 300 },
    { id: "etcd-pvc", title: "StorageClass / PVC Pending", target: "etcd", category: "Storage", severity: "SEV-2", active: has("etcd-pvc"), hint: "VolumeClaimTemplate references missing StorageClass with Delete policy.", blastRadius: ["etcd", "apiserver"], remediationCmd: "kubectl patch sc fast-nvme -p '{\"volumeBindingMode\":\"WaitForFirstConsumer\"}'", relatedLab: "cap13", mttrTargetSec: 240 },
    { id: "metrics-drop", title: "Prometheus Scrape Blindspot", target: "metrics", category: "Observability", severity: "SEV-2", active: has("metrics-drop"), hint: "Metrics path drifted to /broken-metrics and critical alerts hit null-drop.", blastRadius: ["metrics"], remediationCmd: "kubectl apply -f prometheus.yaml -f alertmanager.yaml", relatedLab: "cap19", mttrTargetSec: 180 },
  ];

  const healthyNodes = nodes.filter((n) => n.status === "up").length;
  const degradedNodes = nodes.filter((n) => n.status === "degraded").length;
  const downNodes = nodes.filter((n) => n.status === "down").length;
  const avgLatencyMs = Math.round(nodes.reduce((s, n) => s + (n.latencyMs || 0), 0) / nodes.length);
  const errorRatePct = Math.round((nodes.reduce((s, n) => s + (n.errorRatePct || 0), 0) / nodes.length) * 10) / 10;
  const summary: TopologySummary = {
    healthyNodes, degradedNodes, downNodes, totalNodes: nodes.length,
    avgLatencyMs, errorRatePct, activeCount: chaosActive.size,
    clusterLive: true, incidentSince: chaosSince || undefined,
  };
  return { nodes, edges, drills, activeFault: Array.from(chaosActive).sort(), summary, events: [...chaosEvents] };
}

export function clientChaosInject(fault: string): TopologySnapshot {
  if (chaosActive.size === 0) chaosSince = new Date().toISOString();
  chaosActive.add(fault);
  pushChaosEvent("inject", "error", `Injected fault: ${fault} (blast cascade active)`);
  return getClientTopology();
}

export function clientChaosHeal(fault = "all"): TopologySnapshot {
  if (!fault || fault === "all") {
    if (chaosSince) {
      const mttr = Math.max(0, Math.round((Date.now() - new Date(chaosSince).getTime()) / 1000));
      pushChaosEvent("mttr", "ok", `All faults healed — MTTR: ${mttr}s`);
    } else {
      pushChaosEvent("heal", "ok", "Cluster healed — all nodes nominal");
    }
    chaosActive = new Set();
    chaosSince = "";
  } else {
    chaosActive.delete(fault);
    pushChaosEvent("heal", "ok", `Healed fault: ${fault}`);
    if (chaosActive.size === 0) chaosSince = "";
  }
  return getClientTopology();
}

export function clientChaosPreset(preset: "random" | "storm"): TopologySnapshot {
  const pool = ["dns-down", "gateway-down", "netpol-block", "scale-zero", "oom-crash", "apiserver-down", "etcd-pvc", "metrics-drop"];
  if (chaosActive.size === 0) chaosSince = new Date().toISOString();
  if (preset === "storm") {
    ["dns-down", "gateway-down", "metrics-drop"].forEach((f) => chaosActive.add(f));
    pushChaosEvent("preset", "error", "SEV-1 Cascade Storm triggered (dns-down, gateway-down, metrics-drop)");
  } else {
    const pick = pool[Math.floor(Math.random() * pool.length)];
    chaosActive.add(pick);
    pushChaosEvent("preset", "warn", `Random blind-triage fault injected: ${pick}`);
  }
  return getClientTopology();
}

export function clientChaosProbe(): ProbeResult {
  const topo = getClientTopology();
  const byId = new Map(topo.nodes.map((n) => [n.id, n]));
  const order = ["gateway", "apiserver", "coredns", "netpol", "workload", "metrics"];
  const hops: ProbeHop[] = [];
  let failed = false;
  let failReason = "";
  let totalMs = 0;
  let httpCode = 200;
  for (const id of order) {
    const n = byId.get(id)!;
    if (failed) {
      hops.push({ node: id, label: n.label, status: "skipped", latencyMs: 0, detail: "Skipped due to upstream failure" });
      continue;
    }
    totalMs += n.latencyMs || 0;
    if (n.status === "down") {
      failed = true;
      failReason = `${n.label} failed`;
      httpCode = id === "coredns" ? 504 : 503;
      hops.push({ node: id, label: n.label, status: "failed", latencyMs: n.latencyMs || 0, detail: n.rootCauses?.[0] || "Connection refused / timeout" });
    } else if (n.status === "degraded") {
      hops.push({ node: id, label: n.label, status: "slow", latencyMs: n.latencyMs || 0, detail: "High latency / partial error rate" });
    } else {
      hops.push({ node: id, label: n.label, status: "ok", latencyMs: n.latencyMs || 0, detail: "Healthy response" });
    }
  }
  const summary = failed ? `HTTP ${httpCode} — request halted at ${failReason}` : "HTTP 200 OK — end-to-end request succeeded";
  pushChaosEvent("probe", failed ? "error" : "ok", `${summary} (${totalMs}ms)`);
  return { ok: !failed, httpCode, totalMs, summary, checkedAt: new Date().toISOString().slice(11, 19), hops };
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
      const doc: unknown = JSON.parse(content);
      const res = lookupDotPath(doc, c.key);
      const val = res.found ? res.value : "";
      const hit = res.found && (c.equals ? val === c.equals : c.contains ? val.includes(c.contains) : true);
      const passed = c.absent ? !hit : hit;
      return { id: c.id, desc: c.desc, kind: c.kind, points: c.points, earned: passed ? c.points : 0, passed, actual: val, expect: c.equals || c.contains, message: passed ? "matched" : `got ${res.found ? val : "missing"}`, why: c.why };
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
  // Indentation-aware multi-document YAML dot-path lookup mirroring internal/grader/behavioral.go.
  const res = lookupYAMLKey(content, c.key || "");
  const val = res.found ? res.value : "";
  const hit = res.found && (c.equals ? val === c.equals : c.contains ? val.includes(c.contains) : true);
  const passed = c.absent ? !hit : hit;
  return { id: c.id, desc: c.desc, kind: c.kind, points: c.points, earned: passed ? c.points : 0, passed, actual: val, expect: c.equals || c.contains, message: passed ? "matched" : `got ${res.found ? val : "missing"}`, why: c.why };
}

type YamlLineRec = { indent: number; text: string };

function formatYamlVal(v: unknown): string {
  if (v === null || v === undefined) return "null";
  if (typeof v === "string") return v;
  if (typeof v === "boolean" || typeof v === "number") return String(v);
  return JSON.stringify(v);
}

function lookupDotPath(doc: unknown, keyPath: string): { found: boolean; value: string } {
  if (!keyPath) return { found: false, value: "" };
  return lookupDotParts(doc, keyPath.split("."));
}

function lookupDotParts(cur: unknown, parts: string[]): { found: boolean; value: string } {
  if (parts.length === 0) return { found: true, value: formatYamlVal(cur) };
  if (Array.isArray(cur)) {
    if (!/^\d+$/.test(parts[0])) return { found: false, value: "" };
    const idx = Number(parts[0]);
    if (idx < 0 || idx >= cur.length) return { found: false, value: "" };
    return lookupDotParts(cur[idx], parts.slice(1));
  }
  if (cur && typeof cur === "object") {
    const node = cur as Record<string, unknown>;
    // Try longest literal dotted key first (e.g. "kubernetes.io/metadata.name", "limits.memory").
    for (let end = parts.length; end >= 1; end--) {
      const k = parts.slice(0, end).join(".");
      if (Object.prototype.hasOwnProperty.call(node, k)) {
        const hit = lookupDotParts(node[k], parts.slice(end));
        if (hit.found) return hit;
      }
    }
  }
  return { found: false, value: "" };
}

export function lookupYAMLKey(text: string, keyPath: string): { found: boolean; value: string } {
  if (!keyPath.trim()) return { found: false, value: "" };
  const docs = text.replace(/\r\n/g, "\n").split("\n---");
  for (const docText of docs) {
    const root = parseSimpleYAMLDoc(docText);
    if (root === null || root === undefined) continue;
    const hit = lookupDotPath(root, keyPath);
    if (hit.found) return hit;
  }
  return { found: false, value: "" };
}

function isBlockScalarMarker(s: string): boolean {
  return s === "|" || s === ">" || s === "|-" || s === ">-";
}

function stripYAMLComment(s: string): string {
  let inSingle = false;
  let inDouble = false;
  for (let i = 0; i < s.length; i++) {
    const ch = s[i];
    if (ch === "'" && !inDouble) inSingle = !inSingle;
    else if (ch === '"' && !inSingle && (i === 0 || s[i - 1] !== "\\")) inDouble = !inDouble;
    else if (ch === "#" && !inSingle && !inDouble) {
      if (i === 0 || s[i - 1] === " " || s[i - 1] === "\t") return s.slice(0, i);
    }
  }
  return s;
}

function splitYAMLKV(line: string): [string, string] | null {
  let inSingle = false;
  let inDouble = false;
  for (let i = 0; i < line.length; i++) {
    const ch = line[i];
    if (ch === "'" && !inDouble) inSingle = !inSingle;
    else if (ch === '"' && !inSingle && (i === 0 || line[i - 1] !== "\\")) inDouble = !inDouble;
    else if (ch === ":" && !inSingle && !inDouble) {
      if (i === line.length - 1 || line[i + 1] === " " || line[i + 1] === "\t") {
        let k = line.slice(0, i).trim();
        if ((k.startsWith('"') && k.endsWith('"')) || (k.startsWith("'") && k.endsWith("'"))) {
          if (k.length >= 2) k = k.slice(1, -1);
        }
        return [k, line.slice(i + 1).trim()];
      }
    }
  }
  return null;
}

function parseYAMLScalar(raw: string): unknown {
  const s = raw.trim();
  if (s === "" || s === "null" || s === "~") return null;
  if (s === "true") return true;
  if (s === "false") return false;
  if ((s.startsWith('"') && s.endsWith('"')) || (s.startsWith("'") && s.endsWith("'"))) {
    if (s.length >= 2) return s.slice(1, -1);
  }
  if (s.startsWith("[") && s.endsWith("]")) {
    const inner = s.slice(1, -1).trim();
    if (!inner) return [];
    return inner.split(",").map((p) => parseYAMLScalar(p));
  }
  if (/^-?\d+$/.test(s)) return Number.parseInt(s, 10);
  if (/^-?\d+\.\d+$/.test(s)) return Number.parseFloat(s);
  return s;
}

function collectYAMLBlockScalar(recs: YamlLineRec[], idx: number, minIndent: number): [string, number] {
  const parts: string[] = [];
  while (idx < recs.length && recs[idx].indent >= minIndent) {
    parts.push(recs[idx].text);
    idx++;
  }
  return [parts.join("\n"), idx];
}

function parseYAMLBlock(recs: YamlLineRec[], idx: number, baseIndent: number): [unknown, number] {
  if (idx >= recs.length) return [null, idx];
  const isSeqItem = (t: string) => t.startsWith("- ") || t === "-";
  if (isSeqItem(recs[idx].text)) {
    const arr: unknown[] = [];
    while (idx < recs.length && recs[idx].indent === baseIndent && isSeqItem(recs[idx].text)) {
      const after = recs[idx].text.slice(1).trim();
      const itemIndent = recs[idx].indent;
      idx++;
      if (!after) {
        if (idx < recs.length && recs[idx].indent > itemIndent) {
          const [v, next] = parseYAMLBlock(recs, idx, recs[idx].indent);
          arr.push(v);
          idx = next;
        } else {
          arr.push(null);
        }
        continue;
      }
      const kv = splitYAMLKV(after);
      if (kv) {
        const [k, vStr] = kv;
        const m: Record<string, unknown> = {};
        if (vStr === "" || isBlockScalarMarker(vStr)) {
          if (idx < recs.length && recs[idx].indent > itemIndent) {
            if (isBlockScalarMarker(vStr)) {
              [m[k], idx] = collectYAMLBlockScalar(recs, idx, recs[idx].indent);
            } else {
              [m[k], idx] = parseYAMLBlock(recs, idx, recs[idx].indent);
            }
          } else {
            m[k] = "";
          }
        } else {
          m[k] = parseYAMLScalar(vStr);
        }
        if (idx < recs.length && recs[idx].indent > itemIndent && !recs[idx].text.startsWith("- ")) {
          const subIndent = recs[idx].indent;
          while (idx < recs.length && recs[idx].indent === subIndent && !recs[idx].text.startsWith("- ")) {
            const skv = splitYAMLKV(recs[idx].text);
            if (!skv) { idx++; continue; }
            const [sk, sv] = skv;
            idx++;
            if (sv === "" || isBlockScalarMarker(sv)) {
              if (idx < recs.length && recs[idx].indent > subIndent) {
                if (isBlockScalarMarker(sv)) {
                  [m[sk], idx] = collectYAMLBlockScalar(recs, idx, recs[idx].indent);
                } else {
                  [m[sk], idx] = parseYAMLBlock(recs, idx, recs[idx].indent);
                }
              } else if (idx < recs.length && recs[idx].indent === subIndent && isSeqItem(recs[idx].text)) {
                [m[sk], idx] = parseYAMLBlock(recs, idx, recs[idx].indent);
              } else {
                m[sk] = "";
              }
            } else {
              m[sk] = parseYAMLScalar(sv);
            }
          }
        }
        arr.push(m);
      } else {
        arr.push(parseYAMLScalar(after));
      }
    }
    return [arr, idx];
  }

  const m: Record<string, unknown> = {};
  while (idx < recs.length && recs[idx].indent === baseIndent) {
    if (recs[idx].text.startsWith("- ")) break;
    const kv = splitYAMLKV(recs[idx].text);
    if (!kv) { idx++; continue; }
    const [k, vStr] = kv;
    idx++;
    if (vStr === "" || isBlockScalarMarker(vStr)) {
      if (idx < recs.length && recs[idx].indent > baseIndent) {
        if (isBlockScalarMarker(vStr)) {
          [m[k], idx] = collectYAMLBlockScalar(recs, idx, recs[idx].indent);
        } else {
          [m[k], idx] = parseYAMLBlock(recs, idx, recs[idx].indent);
        }
      } else if (idx < recs.length && recs[idx].indent === baseIndent && isSeqItem(recs[idx].text)) {
        [m[k], idx] = parseYAMLBlock(recs, idx, recs[idx].indent);
      } else {
        m[k] = "";
      }
    } else {
      m[k] = parseYAMLScalar(vStr);
    }
  }
  return [m, idx];
}

function parseSimpleYAMLDoc(doc: string): unknown {
  const recs: YamlLineRec[] = [];
  for (const raw of doc.split("\n")) {
    if (!raw.trim()) continue;
    const leadStripped = raw.replace(/^ +/, "");
    if (leadStripped.startsWith("#") || leadStripped.trim() === "---" || leadStripped.trim() === "...") continue;
    const noComment = stripYAMLComment(leadStripped).replace(/[ \t]+$/, "");
    if (!noComment.trim()) continue;
    recs.push({ indent: raw.length - leadStripped.length, text: noComment });
  }
  if (!recs.length) return null;
  const [val] = parseYAMLBlock(recs, 0, recs[0].indent);
  return val;
}
