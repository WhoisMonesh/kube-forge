import { getClientTopology, listVfsDiffSummary, getVfsFile, saveVfsFile } from "./wasmRuntime";

const CTX_KEY = "kf.wasm.activeContext";
const SNAP_KEY = "kf.wasm.snapshots";
const ROOM_KEY = "kf.wasm.warrooms";

export function wasmClusterContexts() {
  const active = localStorage.getItem(CTX_KEY) || "kf-prod-east";
  const contexts = [
    { name: "kf-prod-east", cluster: "prod-east-tabernetes", namespace: "sev1-checkout", region: "us-east-1", version: "v1.34.0", role: "production", live: true },
    { name: "kf-staging-west", cluster: "staging-west-wasm", namespace: "edge-ingress", region: "us-west-2", version: "v1.34.0", role: "staging", live: false },
    { name: "kf-dr-eu", cluster: "dr-eu-wasm", namespace: "api-tier", region: "eu-central-1", version: "v1.33.8", role: "disaster-recovery", live: false },
  ].map((c) => ({ ...c, active: c.name === active }));
  return { active, contexts };
}

export function wasmUseContext(ctx: string) {
  localStorage.setItem(CTX_KEY, ctx);
  return { ok: true, ...wasmClusterContexts() };
}

export function wasmSecurityEvents(severity = "ALL") {
  const topo = getClientTopology();
  const active = new Set(topo.activeFault);
  const t = new Date().toISOString().slice(11, 19);
  let events = [
    { id: "sec-100", time: t, source: "audit", severity: "INFO", rule: "PolicyLoaded", namespace: "kube-system", resource: "policy/audit.k8s.io", user: "system:apiserver", message: "Audit policy active (Metadata level on secrets, RequestResponse on RBAC mutations)." },
    { id: "sec-101", time: t, source: "psa", severity: "WARNING", rule: "RestrictedProfileCheck", namespace: "sev1-checkout", resource: "deployment/checkout", user: "deployment-controller", message: "Verified runAsNonRoot=true, allowPrivilegeEscalation=false, seccompProfile=RuntimeDefault." },
    { id: "sec-102", time: t, source: "falco", severity: "INFO", rule: "PackageManagerMonitorActive", namespace: "all", resource: "daemonset/falco", user: "root", message: "Watching container executions for apk, apt-get, yum, and unexpected shell spawns." },
  ];
  if (active.has("apiserver-down")) events.unshift({ id: "sec-api", time: t, source: "audit", severity: "CRITICAL", rule: "APIServerFlagDrift", namespace: "kube-system", resource: "pod/kube-apiserver", user: "system:node", message: "Detected anonymous-auth / authorization-mode / etcd TLS endpoint misconfiguration!" });
  if (active.has("netpol-block")) events.unshift({ id: "sec-np", time: t, source: "falco", severity: "ERROR", rule: "UnexpectedIngressDrop", namespace: "api-tier", resource: "networkpolicy/allow-frontend-to-api", user: "cni", message: "Repeated TCP SYN drops between frontend tier and backend pods." });
  if (active.has("oom-crash")) events.unshift({ id: "sec-oom", time: t, source: "falco", severity: "ERROR", rule: "ContainerOOMKilled", namespace: "sev1-checkout", resource: "deployment/checkout", user: "kubelet", message: "Process terminated with exit code 137 (OOMKilled at 16Mi memory limit)." });
  if (active.has("metrics-drop")) events.unshift({ id: "sec-met", time: t, source: "audit", severity: "WARNING", rule: "AlertmanagerBlackhole", namespace: "observability", resource: "configmap/alertmanager", user: "platform-bot", message: "Critical alert route redirected to null-drop receiver." });
  const f = severity.toUpperCase();
  if (f && f !== "ALL") events = events.filter((e) => e.severity === f);
  return { events, count: events.length };
}

export const WASM_SPRINTS = [
  { id: "sprint-gateway", title: "Gateway API & Traffic Sprint", description: "HTTPRoute attachments, TLS listeners, selectors, and DNS recovery.", bankId: "capstone-incidents", minutes: 15, questionIds: ["cap01", "cap02", "cap03"], difficulty: "SEV-1" },
  { id: "sprint-rbac", title: "RBAC & Zero-Trust Sprint", description: "Least-privilege Roles, SA tokens, Audit Policies, Falco, and seccomp.", bankId: "capstone-incidents", minutes: 15, questionIds: ["cap09", "cap10", "cap11", "cap12"], difficulty: "Security" },
  { id: "sprint-cp", title: "Control Plane & etcd Sprint", description: "kube-apiserver static pod flags, kubelet systemd, etcd encryption & PDB.", bankId: "capstone-incidents", minutes: 15, questionIds: ["cap05", "cap06", "cap07", "cap08"], difficulty: "Core" },
  { id: "sprint-scale", title: "OOM, Quota & HPA Sprint", description: "Fix OOMKills, exhausted ResourceQuotas, HPA thrash, and CronJob storms.", bankId: "capstone-incidents", minutes: 10, questionIds: ["cap16", "cap17", "cap18"], difficulty: "Ops" },
  { id: "sprint-storage", title: "StatefulSet, Config & GitOps Sprint", description: "Repair StorageClasses, PVC access modes, subPath mounts, Helm & Kustomize.", bankId: "capstone-incidents", minutes: 12, questionIds: ["cap13", "cap14", "cap15"], difficulty: "Data" },
];

export const WASM_SCHEMAS = [
  { resource: "deployment", apiVersion: "apps/v1", kind: "Deployment", summary: "Declarative updates for stateless Pods and ReplicaSets.", fields: ["spec.replicas (int32)", "spec.selector.matchLabels", "spec.template.spec.containers[].image", "spec.template.spec.containers[].resources.limits.memory"], example: "apiVersion: apps/v1\nkind: Deployment\nmetadata:\n  name: web\nspec:\n  replicas: 2\n  selector:\n    matchLabels:\n      app: web\n  template:\n    metadata:\n      labels:\n        app: web\n    spec:\n      containers:\n        - name: web\n          image: nginx:1.27-alpine" },
  { resource: "httproute", apiVersion: "gateway.networking.k8s.io/v1", kind: "HTTPRoute", summary: "Gateway API HTTP routing rules attached via parentRefs.", fields: ["spec.parentRefs[].name", "spec.rules[].backendRefs[].name", "spec.rules[].backendRefs[].port"], example: "apiVersion: gateway.networking.k8s.io/v1\nkind: HTTPRoute\nmetadata:\n  name: app-route\nspec:\n  parentRefs:\n    - name: prod-gw\n  rules:\n    - backendRefs:\n        - name: app-svc\n          port: 80" },
  { resource: "networkpolicy", apiVersion: "networking.k8s.io/v1", kind: "NetworkPolicy", summary: "L3/L4 ingress and egress pod firewall rules.", fields: ["spec.podSelector.matchLabels", "spec.policyTypes (Ingress|Egress)", "spec.ingress[].from[].namespaceSelector", "spec.egress[].ports[]"], example: "apiVersion: networking.k8s.io/v1\nkind: NetworkPolicy\nmetadata:\n  name: allow-web\nspec:\n  podSelector:\n    matchLabels:\n      tier: backend\n  policyTypes: [Ingress]" },
  { resource: "poddisruptionbudget", apiVersion: "policy/v1", kind: "PodDisruptionBudget", summary: "Protects voluntary evictions during drains and upgrades.", fields: ["spec.minAvailable", "spec.maxUnavailable", "spec.selector.matchLabels"], example: "apiVersion: policy/v1\nkind: PodDisruptionBudget\nmetadata:\n  name: web-pdb\nspec:\n  minAvailable: 1\n  selector:\n    matchLabels:\n      app: web" },
  { resource: "storageclass", apiVersion: "storage.k8s.io/v1", kind: "StorageClass", summary: "Dynamic provisioning, reclaimPolicy, and volumeBindingMode.", fields: ["provisioner", "reclaimPolicy (Retain|Delete)", "volumeBindingMode"], example: "apiVersion: storage.k8s.io/v1\nkind: StorageClass\nmetadata:\n  name: fast-nvme\nprovisioner: kubernetes.io/no-provisioner\nreclaimPolicy: Retain\nvolumeBindingMode: WaitForFirstConsumer" },
  { resource: "role", apiVersion: "rbac.authorization.k8s.io/v1", kind: "Role", summary: "Namespaced least-privilege RBAC rules.", fields: ["rules[].apiGroups[]", "rules[].resources[]", "rules[].verbs[]"], example: "apiVersion: rbac.authorization.k8s.io/v1\nkind: Role\nmetadata:\n  name: reader\nrules:\n  - apiGroups: [\"apps\"]\n    resources: [\"deployments\"]\n    verbs: [\"get\", \"list\", \"watch\"]" },
  { resource: "resourcequota", apiVersion: "v1", kind: "ResourceQuota", summary: "Aggregate CPU, memory, and object caps per namespace.", fields: ["spec.hard.pods", "spec.hard.services", "spec.hard[\"limits.memory\"]"], example: "apiVersion: v1\nkind: ResourceQuota\nmetadata:\n  name: tenant-quota\nspec:\n  hard:\n    pods: \"20\"\n    limits.memory: 8Gi" },
  { resource: "hpa", apiVersion: "autoscaling/v2", kind: "HorizontalPodAutoscaler", summary: "Scales workload replicas from CPU/memory utilization.", fields: ["spec.scaleTargetRef.name", "spec.minReplicas", "spec.maxReplicas"], example: "apiVersion: autoscaling/v2\nkind: HorizontalPodAutoscaler\nmetadata:\n  name: web-hpa\nspec:\n  scaleTargetRef:\n    apiVersion: apps/v1\n    kind: Deployment\n    name: web\n  minReplicas: 2\n  maxReplicas: 10" },
];

interface StoredSnap { id: string; label: string; createdAt: string; bankId: string; seed: string; files: Record<string, string>; }
function readSnaps(): StoredSnap[] {
  try { return JSON.parse(localStorage.getItem(SNAP_KEY) || "[]"); } catch { return []; }
}
export function wasmListSnapshots() {
  return { snapshots: readSnaps().map((s) => ({ id: s.id, label: s.label, createdAt: s.createdAt, bankId: s.bankId, seed: s.seed, fileCount: Object.keys(s.files).length })) };
}
export function wasmSaveSnapshot(bankId: string, seed: string, label: string) {
  const sum = listVfsDiffSummary();
  const files: Record<string, string> = {};
  for (const p of sum.all) {
    const c = getVfsFile(p);
    if (c !== null) files[p] = c;
  }
  const id = "snap-" + Date.now().toString(36);
  const next: StoredSnap = { id, label: label || `${bankId} (${seed})`, createdAt: new Date().toISOString(), bankId, seed, files };
  localStorage.setItem(SNAP_KEY, JSON.stringify([next, ...readSnaps()].slice(0, 20)));
  return { ok: true, id, label: next.label, fileCount: Object.keys(files).length };
}
export function wasmRestoreSnapshot(id: string) {
  const found = readSnaps().find((s) => s.id === id);
  if (!found) throw new Error("snapshot not found");
  for (const [p, c] of Object.entries(found.files)) saveVfsFile(p, c);
  return { ok: true, id: found.id, bankId: found.bankId, seed: found.seed };
}
export function wasmDeleteSnapshot(id: string) {
  localStorage.setItem(SNAP_KEY, JSON.stringify(readSnaps().filter((s) => s.id !== id)));
}

export function wasmValidatePack(payload: { exam?: { id?: string; domainWeights?: Record<string, number>; questions?: unknown[] } }) {
  const ex = payload?.exam;
  if (!ex?.id || !Array.isArray(ex.questions) || ex.questions.length === 0) throw new Error("exam.id and non-empty exam.questions required");
  const sum = Object.values(ex.domainWeights || {}).reduce((a, b) => a + Number(b || 0), 0);
  if (sum !== 100) throw new Error(`domainWeights must sum to 100 (got ${sum})`);
  return { ok: true, validated: true, bankId: ex.id, questions: ex.questions.length, message: "Bank pack validated locally in browser." };
}

interface StoredRoom { code: string; title: string; bankId: string; seed: string; fault: string; createdAt: string; leaderboard: { handle: string; scorePct: number; mttrSec: number; submittedAt: string }[]; }
function readRooms(): Record<string, StoredRoom> {
  try { return JSON.parse(localStorage.getItem(ROOM_KEY) || "{}"); } catch { return {}; }
}
export function wasmWarRoomCreate(title: string, bankId = "capstone-incidents", fault = "storm") {
  const code = Math.random().toString(16).slice(2, 8).toUpperCase();
  const room: StoredRoom = { code, title: title || `SEV-1 War Room ${code}`, bankId, seed: code.toLowerCase(), fault, createdAt: new Date().toISOString(), leaderboard: [] };
  const all = readRooms();
  all[code] = room;
  localStorage.setItem(ROOM_KEY, JSON.stringify(all));
  return room;
}
export function wasmWarRoomGet(code: string) {
  const room = readRooms()[code.toUpperCase()];
  if (!room) throw new Error("war room not found");
  return room;
}
export function wasmWarRoomSubmit(code: string, handle: string, scorePct: number, mttrSec: number) {
  const all = readRooms();
  const room = all[code.toUpperCase()];
  if (!room) throw new Error("war room not found");
  room.leaderboard.push({ handle, scorePct, mttrSec, submittedAt: new Date().toISOString().slice(11, 19) });
  room.leaderboard.sort((a, b) => (b.scorePct !== a.scorePct ? b.scorePct - a.scorePct : a.mttrSec - b.mttrSec));
  all[room.code] = room;
  localStorage.setItem(ROOM_KEY, JSON.stringify(all));
  return room;
}
