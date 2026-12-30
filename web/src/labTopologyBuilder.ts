import type { CheckResult, LabOverview, QuestionDetail, QuestionResult, TopologySnapshot } from "./api";

export type ScenarioArchetype =
  | "gateway"
  | "network"
  | "rbac"
  | "storage"
  | "controlplane"
  | "scaling"
  | "workload";

export type NodeHealth = "up" | "degraded" | "down" | "starting";

export type ViewMode = "live" | "broken" | "after";

export interface LabTopoNode {
  id: string;
  label: string;
  sublabel: string;
  kind: string;
  namespace: string;
  resource: string;
  x: number;
  y: number;
  bootOrder: number;
  status: NodeHealth;
  latencyMs: number;
  errorRatePct: number;
  rps: number;
  podSummary?: string;
  podStatus?: string;
  boundChecks: CheckResult[];
  rootCauses: string[];
  diagCommands: string[];
  filePath?: string;
  chaosTargetId?: string;
}

export interface LabTopoEdge {
  from: string;
  to: string;
  label: string;
  status: NodeHealth;
  latencyMs: number;
}

export interface StartupStep {
  order: number;
  nodeId: string;
  title: string;
  detail: string;
  state: "done" | "active" | "blocked";
}

export interface LabScenarioGraph {
  archetype: ScenarioArchetype;
  archetypeLabel: string;
  phase: "broken" | "fixing" | "healthy";
  httpCode: number;
  avgLatencyMs: number;
  errorRatePct: number;
  healthyNodes: number;
  totalNodes: number;
  nodes: LabTopoNode[];
  edges: LabTopoEdge[];
  brokenItems: string[];
  remediationItems: { label: string; command?: string; filePath?: string }[];
  startupSequence: StartupStep[];
  matchingPods: LabOverview["pods"];
  matchingEvents: LabOverview["events"];
  probeOrder: string[];
}

function detectArchetype(q: QuestionDetail): { type: ScenarioArchetype; label: string } {
  const hay = `${q.title} ${q.domain} ${q.markdown}`.toLowerCase();
  if (/httproute|gateway|ingress|tls|cert|edge|503|404/.test(hay) && /gateway|httproute|ingress|route/.test(hay)) {
    return { type: "gateway", label: "Gateway API & Edge Traffic" };
  }
  if (/networkpolicy|netpol|micro-seg|isolation|egress|default-deny|coredns|dns/.test(hay)) {
    return { type: "network", label: "Network Policy & DNS Isolation" };
  }
  if (/rbac|rolebinding|clusterrole|serviceaccount|psa|pod security|seccomp|apparmor|falco|audit|privileged|nonroot|supply chain|cosign/.test(hay)) {
    return { type: "rbac", label: "RBAC, Admission & Security" };
  }
  if (/storageclass|pvc|persistentvolume|statefulset|volume|headless|postgres|pgdata/.test(hay)) {
    return { type: "storage", label: "Stateful Storage & Persistence" };
  }
  if (/kube-apiserver|kubelet|etcd|encryption|static pod|scheduler|control plane|drain|disruptionbudget|\bpdb\b/.test(hay)) {
    return { type: "controlplane", label: "Control Plane & Resilience" };
  }
  if (/hpa|horizontalpodautoscaler|resourcequota|limitrange|cronjob|oom|quota|autoscale|job storm/.test(hay)) {
    return { type: "scaling", label: "Scaling, Quotas & Batch" };
  }
  return { type: "workload", label: "Workload, Service & Config" };
}

function matchChecksToNode(checks: CheckResult[], nodeId: string, kind: string): CheckResult[] {
  const k = kind.toLowerCase();
  return checks.filter((c) => {
    const h = `${c.id} ${c.desc} ${c.kind} ${c.message}`.toLowerCase();
    switch (nodeId) {
      case "gateway":
        return /gateway|httproute|route|tls|listener|parentref|cert|ingress/.test(h);
      case "netpol":
        return /networkpolicy|netpol|policy|ingress|egress|isolation|allow|deny|untrusted|admin|reach/.test(h);
      case "dns":
        return /dns|coredns|corefile|upstream|forward|loop/.test(h);
      case "rbac":
        return /rbac|role|binding|can-i|\bsa\b|serviceaccount|psa|namespace|audit|falco|policy|verify|cve/.test(h) && !/container\b/.test(h);
      case "service":
        return /service|svc|selector|nodeport|clusterip|endpoint|targetport|port|headless|reach/.test(h);
      case "storage":
        return /storage|pvc|pv\b|storageclass|reclaim|binding|accessmode|subpath|volume|stateful|mount/.test(h);
      case "config":
        return /config|secret|env|cm\b|file|manifest|yaml|json|values|kustomize|probe|health|subpath|mount|aescbc|identity/.test(h);
      case "control":
        return /apiserver|etcd|kubelet|encryption|pdb|disruption|priority|drain|static|scheduler|taint|toleration|affinity|nodeselector|crd|anonymous-auth|aescbc/.test(h);
      case "quota":
        return /quota|limit|hpa|scale|replica|schedule|concurrency|history|oom|memory|cpu/.test(h);
      case "metrics":
        return /metric|prometheus|alert|scrape|monitor|log|audit|falco|event|fluent|parser/.test(h);
      case "workload":
        return /deploy|pod|container|image|command|entry|replica|ready|restart|cronjob|job|stateful|daemonset|app|crash|oom|security|securitycontext|privileged|nonroot|runasnonroot|runasuser|\buid\b|escalation|seccomp|memory|probe/.test(h);
      default:
        return h.includes(k);
    }
  });
}

function findMatchingFile(stagedFiles: string[], nodeId: string): string | undefined {
  const byHint = (pats: RegExp[]) => stagedFiles.find((f) => pats.some((p) => p.test(f.toLowerCase())));
  switch (nodeId) {
    case "gateway":
      return byHint([/gateway/, /httproute/, /ingress/, /route/]);
    case "netpol":
      return byHint([/netpol/, /network/]);
    case "dns":
      return byHint([/corefile/, /coredns/, /dns/]);
    case "rbac":
      return byHint([/role/, /rbac/, /namespace/, /audit/, /policy/, /falco/, /verify/]);
    case "service":
      return byHint([/service/, /svc/]);
    case "storage":
      return byHint([/storage/, /pvc/, /stateful/]);
    case "config":
      return byHint([/config/, /secret/, /values/, /kustom/, /encrypt/]);
    case "control":
      return byHint([/apiserver/, /kubelet/, /etcd/, /pdb/, /priority/]);
    case "quota":
      return byHint([/quota/, /hpa/, /cronjob/, /limit/]);
    case "metrics":
      return byHint([/prom/, /alert/, /falco/, /diagnostics/]);
    case "workload":
      return byHint([/deploy/, /pod/, /stateful/, /cronjob/]);
    default:
      return undefined;
  }
}

function extractFaultNodesFromGlobalChaos(topo: TopologySnapshot | null): Set<string> {
  const set = new Set<string>();
  if (!topo?.activeFault?.length) return set;
  for (const f of topo.activeFault) {
    if (f === "dns-down") { set.add("dns"); set.add("service"); }
    if (f === "gateway-down") { set.add("gateway"); set.add("service"); }
    if (f === "netpol-block") { set.add("netpol"); set.add("service"); }
    if (f === "oom-crash") { set.add("workload"); }
    if (f === "etcd-pvc") { set.add("storage"); }
    if (f === "apiserver-down") { set.add("control"); set.add("workload"); }
    if (f === "scale-zero") { set.add("workload"); set.add("quota"); }
    if (f === "metrics-drop") { set.add("metrics"); }
  }
  return set;
}

export function buildLabTopology(opts: {
  qDetail: QuestionDetail;
  liveCheck: QuestionResult | null;
  overview: LabOverview | null;
  globalTopo: TopologySnapshot | null;
  stagedFiles: string[];
  viewMode: ViewMode;
}): LabScenarioGraph {
  const { qDetail, liveCheck, overview, globalTopo, stagedFiles, viewMode } = opts;
  const params = qDetail.params || {};
  const ns = params.namespace || "default";
  const app = params.app || params.dep || params.pod || params.service || "workload";
  const svc = params.svc || params.service || `${app}-svc`;
  const port = params.port || "8080";
  const route = params.routeName || params.route || `${app}-route`;
  const pol = params.policy || "allow-traffic";
  const { type, label: archetypeLabel } = detectArchetype(qDetail);

  const checks = liveCheck?.checks || [];
  const hasChecks = checks.length > 0;
  const allPassed = liveCheck?.verdict === "correct";
  const somePassed = liveCheck?.verdict === "partial" || checks.some((c) => c.passed);

  const matchingPods = (overview?.pods || []).filter(
    (p) => (ns !== "default" && p.namespace === ns) || p.name.includes(app)
  );
  const matchingEvents = (overview?.events || []).filter(
    (e) => (ns !== "default" && e.namespace === ns) || e.object.includes(app) || e.object.includes(svc)
  );
  const liveSvc = (overview?.services || []).find((s) => s.namespace === ns && (s.name === svc || s.name.includes(app)));

  const badPod = matchingPods.find((p) => /CrashLoop|ImagePull|ErrImage|Pending|Error|OOM|Init:/i.test(p.status));
  const runningPod = matchingPods.find((p) => /Running|Succeeded|Completed/i.test(p.status) && !p.ready.startsWith("0/"));

  type BlueprintNode = {
    id: string;
    label: string;
    sublabel: string;
    kind: string;
    resource: string;
    x: number;
    y: number;
    bootOrder: number;
    chaosTargetId?: string;
  };
  type BlueprintEdge = { from: string; to: string; label: string };

  let bpNodes: BlueprintNode[] = [];
  let bpEdges: BlueprintEdge[] = [];
  let probeOrder: string[] = [];

  if (type === "gateway") {
    bpNodes = [
      { id: "client", label: "External Client", sublabel: "HTTPS / curl", kind: "Traffic", resource: "user-traffic", x: 78, y: 145, bootOrder: 5 },
      { id: "gateway", label: "Gateway & Route", sublabel: route, kind: "HTTPRoute", resource: `httproute/${route}`, x: 245, y: 90, bootOrder: 3, chaosTargetId: "gateway" },
      { id: "dns", label: "CoreDNS", sublabel: "kube-dns:53", kind: "DNS", resource: "svc/kube-dns", x: 245, y: 215, bootOrder: 1, chaosTargetId: "dns" },
      { id: "service", label: "Service", sublabel: `${svc}:${port}`, kind: "Service", resource: `svc/${svc}`, x: 430, y: 145, bootOrder: 3, chaosTargetId: "service" },
      { id: "workload", label: "Backend Workload", sublabel: app, kind: "Deployment", resource: `deploy/${app}`, x: 605, y: 95, bootOrder: 4, chaosTargetId: "workload" },
      { id: "rbac", label: "Namespace / PSA", sublabel: ns, kind: "Namespace", resource: `ns/${ns}`, x: 605, y: 215, bootOrder: 1 },
    ];
    bpEdges = [
      { from: "client", to: "gateway", label: `TLS :${port}` },
      { from: "client", to: "dns", label: "resolve" },
      { from: "gateway", to: "service", label: "backendRef" },
      { from: "dns", to: "service", label: "SRV" },
      { from: "service", to: "workload", label: "endpoints" },
      { from: "rbac", to: "workload", label: "admission" },
    ];
    probeOrder = ["client", "gateway", "dns", "service", "workload"];
  } else if (type === "network") {
    bpNodes = [
      { id: "client", label: "Caller Pod", sublabel: "frontend / client", kind: "Pod", resource: "pod/frontend", x: 78, y: 105, bootOrder: 4 },
      { id: "untrusted", label: "Untrusted Pod", sublabel: "blocked peer", kind: "Pod", resource: "pod/rogue-client", x: 78, y: 210, bootOrder: 4 },
      { id: "netpol", label: "NetworkPolicy", sublabel: pol, kind: "NetworkPolicy", resource: `netpol/${pol}`, x: 270, y: 145, bootOrder: 2, chaosTargetId: "netpol" },
      { id: "dns", label: "CoreDNS", sublabel: "UDP/TCP 53", kind: "DNS", resource: "svc/kube-dns", x: 455, y: 220, bootOrder: 1, chaosTargetId: "dns" },
      { id: "service", label: "Target Service", sublabel: `${svc}:${port}`, kind: "Service", resource: `svc/${svc}`, x: 455, y: 105, bootOrder: 3, chaosTargetId: "service" },
      { id: "workload", label: "API Workload", sublabel: app, kind: "Deployment", resource: `deploy/${app}`, x: 645, y: 145, bootOrder: 4, chaosTargetId: "workload" },
    ];
    bpEdges = [
      { from: "client", to: "netpol", label: "allow rule" },
      { from: "untrusted", to: "netpol", label: "deny rule" },
      { from: "netpol", to: "service", label: `TCP :${port}` },
      { from: "dns", to: "service", label: "DNS" },
      { from: "service", to: "workload", label: "selector" },
    ];
    probeOrder = ["client", "netpol", "service", "workload"];
  } else if (type === "rbac") {
    bpNodes = [
      { id: "client", label: "Identity / SA", sublabel: params.sa || params.user || "serviceaccount", kind: "ServiceAccount", resource: `sa/${params.sa || "default"}`, x: 78, y: 145, bootOrder: 1 },
      { id: "control", label: "kube-apiserver", sublabel: "AuthN / AuthZ", kind: "APIServer", resource: "pod/kube-apiserver", x: 255, y: 145, bootOrder: 1, chaosTargetId: "control" },
      { id: "rbac", label: "RBAC / PSA Gate", sublabel: params.role || ns, kind: "Policy", resource: `role/${params.role || "policy"}`, x: 440, y: 85, bootOrder: 2 },
      { id: "metrics", label: "Audit / Falco", sublabel: "security events", kind: "Audit", resource: "policy/audit", x: 440, y: 215, bootOrder: 2, chaosTargetId: "metrics" },
      { id: "workload", label: "Protected Pod", sublabel: app, kind: "Workload", resource: `pod/${app}`, x: 635, y: 145, bootOrder: 3, chaosTargetId: "workload" },
    ];
    bpEdges = [
      { from: "client", to: "control", label: "Bearer token" },
      { from: "control", to: "rbac", label: "can-i check" },
      { from: "control", to: "metrics", label: "audit log" },
      { from: "rbac", to: "workload", label: "admit / exec" },
    ];
    probeOrder = ["client", "control", "rbac", "workload"];
  } else if (type === "storage") {
    bpNodes = [
      { id: "client", label: "App Client", sublabel: "DB consumer", kind: "Client", resource: "client", x: 78, y: 145, bootOrder: 5 },
      { id: "service", label: "Headless Svc", sublabel: svc, kind: "Service", resource: `svc/${svc}`, x: 250, y: 100, bootOrder: 2, chaosTargetId: "service" },
      { id: "workload", label: "StatefulSet Pod", sublabel: app, kind: "StatefulSet", resource: `sts/${app}`, x: 440, y: 100, bootOrder: 3, chaosTargetId: "workload" },
      { id: "storage", label: "PVC / Volume", sublabel: params.pvc || "data-pvc", kind: "PVC", resource: `pvc/${params.pvc || "pgdata"}`, x: 440, y: 215, bootOrder: 2, chaosTargetId: "storage" },
      { id: "config", label: "StorageClass", sublabel: params.sc || "fast-sc", kind: "StorageClass", resource: `sc/${params.sc || "default"}`, x: 635, y: 215, bootOrder: 1 },
    ];
    bpEdges = [
      { from: "client", to: "service", label: "SRV DNS" },
      { from: "service", to: "workload", label: "clusterIP: None" },
      { from: "workload", to: "storage", label: "mountPath" },
      { from: "storage", to: "config", label: "provisioner" },
    ];
    probeOrder = ["client", "service", "workload", "storage", "config"];
  } else if (type === "controlplane") {
    bpNodes = [
      { id: "client", label: "Admin / kubectl", sublabel: "kubeconfig", kind: "Client", resource: "kubectl", x: 78, y: 145, bootOrder: 5 },
      { id: "control", label: "kube-apiserver", sublabel: ":6443 TLS", kind: "StaticPod", resource: "pod/kube-apiserver", x: 260, y: 145, bootOrder: 2, chaosTargetId: "control" },
      { id: "storage", label: "etcd Quorum", sublabel: ":2379 encrypted", kind: "etcd", resource: "etcd/data", x: 460, y: 78, bootOrder: 1, chaosTargetId: "storage" },
      { id: "config", label: "Kubelet / Certs", sublabel: "node config", kind: "Config", resource: "kubelet.conf", x: 460, y: 215, bootOrder: 1 },
      { id: "workload", label: "Cluster Pods", sublabel: app, kind: "Workload", resource: `deploy/${app}`, x: 650, y: 145, bootOrder: 3, chaosTargetId: "workload" },
    ];
    bpEdges = [
      { from: "client", to: "control", label: "mTLS :6443" },
      { from: "control", to: "storage", label: "etcd R/W" },
      { from: "control", to: "config", label: "watch/sync" },
      { from: "config", to: "workload", label: "CRI start" },
    ];
    probeOrder = ["client", "control", "storage", "config", "workload"];
  } else if (type === "scaling") {
    bpNodes = [
      { id: "metrics", label: "Metrics / Schedule", sublabel: "CPU / cron tick", kind: "Metrics", resource: "metrics-server", x: 78, y: 145, bootOrder: 2, chaosTargetId: "metrics" },
      { id: "quota", label: "Quota / HPA", sublabel: ns, kind: "Policy", resource: `quota/${ns}`, x: 270, y: 145, bootOrder: 1, chaosTargetId: "quota" },
      { id: "workload", label: "Managed Pods", sublabel: app, kind: "Deployment", resource: `deploy/${app}`, x: 470, y: 145, bootOrder: 3, chaosTargetId: "workload" },
      { id: "service", label: "Service", sublabel: `${svc}:${port}`, kind: "Service", resource: `svc/${svc}`, x: 650, y: 145, bootOrder: 4, chaosTargetId: "service" },
    ];
    bpEdges = [
      { from: "metrics", to: "quota", label: "util %" },
      { from: "quota", to: "workload", label: "scale / admit" },
      { from: "workload", to: "service", label: "ready pods" },
    ];
    probeOrder = ["metrics", "quota", "workload", "service"];
  } else {
    bpNodes = [
      { id: "client", label: "Client Traffic", sublabel: `http :${port}`, kind: "Client", resource: "client", x: 78, y: 145, bootOrder: 5 },
      { id: "service", label: "Service", sublabel: svc, kind: "Service", resource: `svc/${svc}`, x: 255, y: 145, bootOrder: 3, chaosTargetId: "service" },
      { id: "workload", label: "Pod / Deployment", sublabel: app, kind: "Deployment", resource: `deploy/${app}`, x: 455, y: 105, bootOrder: 3, chaosTargetId: "workload" },
      { id: "config", label: "ConfigMap / Secret", sublabel: "env & mounts", kind: "ConfigMap", resource: `cm/${app}`, x: 455, y: 215, bootOrder: 1 },
      { id: "metrics", label: "Probes & Logs", sublabel: "readiness/liveness", kind: "Probe", resource: "kubelet-probe", x: 645, y: 105, bootOrder: 4, chaosTargetId: "metrics" },
    ];
    bpEdges = [
      { from: "client", to: "service", label: `TCP :${port}` },
      { from: "service", to: "workload", label: "endpoints" },
      { from: "config", to: "workload", label: "env / mount" },
      { from: "workload", to: "metrics", label: "/healthz" },
    ];
    probeOrder = ["client", "service", "workload", "metrics"];
  }

  const globalChaosNodes = extractFaultNodesFromGlobalChaos(globalTopo);

  // Build nodes with REAL status derived from viewMode + checks + live pods + chaos
  const nodes: LabTopoNode[] = bpNodes.map((bp) => {
    const bound = matchChecksToNode(checks, bp.id, bp.kind);
    const failedBound = bound.filter((c) => !c.passed);
    const passedBound = bound.filter((c) => c.passed);
    const filePath = findMatchingFile(stagedFiles, bp.id);
    const chaosHit = globalChaosNodes.has(bp.id);

    const rootCauses: string[] = [];
    let status: NodeHealth = "up";

    if (viewMode === "after") {
      status = "up";
    } else if (viewMode === "broken") {
      if (bp.id !== "client" && bp.id !== "untrusted") {
        if (failedBound.length > 0 || (bp.id === "workload" && badPod)) {
          status = "down";
        } else if (bound.length > 0 || bp.id === "workload" || bp.id === "service" || bp.id === "gateway") {
          status = "degraded";
        }
      }
      if (bp.id === "workload" && badPod) rootCauses.push(`Pod ${badPod.name}: ${badPod.status}`);
      failedBound.forEach((c) => rootCauses.push(c.desc));
    } else {
      // Live mode: driven by REAL graded checks + REAL pods + REAL chaos!
      if (chaosHit) {
        status = "down";
        rootCauses.push("Active chaos drill impacting this component");
      }
      if (failedBound.length > 0) {
        status = "down";
        failedBound.forEach((c) => rootCauses.push(`${c.desc}: ${c.message || "failed"}`));
      } else if (bp.id === "workload" && badPod && !allPassed) {
        status = badPod.status.includes("Crash") || badPod.status.includes("OOM") ? "down" : "degraded";
        rootCauses.push(`Live pod ${badPod.name} is ${badPod.status} (${badPod.ready})`);
      } else if (!hasChecks && !allPassed && bp.id !== "client" && bp.id !== "untrusted") {
        // Before the user clicks Check Task, reflect the real incident state cleanly
        if (bp.id === "workload" && badPod) {
          status = "down";
        } else if (bp.id === "workload" || bp.id === "service" || bp.id === "gateway" || bp.id === "netpol" || bp.id === "rbac" || bp.id === "storage" || bp.id === "control" || bp.id === "quota") {
          status = filePath || bp.bootOrder <= 3 ? "degraded" : "up";
        }
      } else if (passedBound.length > 0 && failedBound.length === 0) {
        status = "up";
      }
    }

    // Never mark client healthy if untrusted
    if (bp.id === "untrusted" && viewMode !== "broken") {
      status = allPassed ? "up" : "degraded";
    }

    const podSummary =
      bp.id === "workload" && matchingPods.length > 0
        ? `${matchingPods.filter((p) => !p.ready.startsWith("0/")).length}/${matchingPods.length} ready`
        : bp.id === "service" && liveSvc
        ? `${liveSvc.clusterIP}:${liveSvc.ports}`
        : undefined;

    const latencyMs = status === "down" ? 0 : status === "degraded" ? 420 : bp.id === "client" ? 2 : 8 + bp.bootOrder * 3;
    const errorRatePct = status === "down" ? 100 : status === "degraded" ? 24.5 : 0;
    const rps = status === "down" ? 0 : status === "degraded" ? 38 : 142;

    const diagCommands: string[] = [];
    if (bp.id === "workload") {
      if (params.pod) {
        diagCommands.push(`kubectl get pod ${params.pod} -n ${ns} -o wide`);
        diagCommands.push(`kubectl describe pod ${params.pod} -n ${ns}`);
        diagCommands.push(`kubectl logs ${params.pod} -n ${ns} --tail=40`);
      } else if (params.job) {
        diagCommands.push(`kubectl get job,pods -n ${ns}`);
        diagCommands.push(`kubectl describe job ${params.job} -n ${ns}`);
      } else if (params.cron) {
        diagCommands.push(`kubectl get cronjob,jobs -n ${ns}`);
        diagCommands.push(`kubectl describe cronjob ${params.cron} -n ${ns}`);
      } else if (bp.kind === "StatefulSet") {
        diagCommands.push(`kubectl get statefulset,pods -n ${ns}`);
        diagCommands.push(`kubectl describe statefulset ${app} -n ${ns}`);
      } else {
        diagCommands.push(`kubectl get pods -n ${ns} -o wide`);
        diagCommands.push(`kubectl describe deploy ${app} -n ${ns}`);
        diagCommands.push(`kubectl logs -n ${ns} -l app=${app} --tail=40`);
      }
    } else if (bp.id === "service") {
      diagCommands.push(`kubectl get svc,endpoints -n ${ns}`);
      diagCommands.push(`kubectl describe svc ${svc} -n ${ns}`);
    } else if (bp.id === "gateway") {
      diagCommands.push(`kubectl get gateway,httproute -n ${ns}`);
      diagCommands.push(`kubectl describe httproute ${route} -n ${ns}`);
    } else if (bp.id === "netpol") {
      diagCommands.push(`kubectl get netpol -n ${ns} -o yaml`);
      diagCommands.push(`kubectl describe netpol -n ${ns}`);
    } else if (bp.id === "rbac") {
      diagCommands.push(`kubectl get role,rolebinding,sa -n ${ns}`);
      diagCommands.push(`kubectl auth can-i --list -n ${ns}`);
    } else if (bp.id === "storage") {
      diagCommands.push(`kubectl get sc,pv,pvc -n ${ns}`);
      diagCommands.push(`kubectl describe pvc -n ${ns}`);
    } else if (bp.id === "control") {
      diagCommands.push(`kubectl get nodes,pods -n kube-system`);
      diagCommands.push(`kubectl cluster-info`);
    } else if (bp.id === "quota") {
      diagCommands.push(`kubectl get resourcequota,limitrange,hpa -n ${ns}`);
    } else if (bp.id === "dns") {
      diagCommands.push(`kubectl get svc kube-dns -n kube-system`);
      diagCommands.push(`kubectl get cm coredns -n kube-system -o yaml`);
    } else if (bp.id === "metrics") {
      diagCommands.push(`kubectl get events -n ${ns} --sort-by=.lastTimestamp`);
    } else {
      diagCommands.push(`kubectl get all -n ${ns}`);
    }

    return {
      ...bp,
      namespace: ns,
      status,
      latencyMs,
      errorRatePct,
      rps,
      podSummary,
      podStatus: bp.id === "workload" ? badPod?.status || runningPod?.status : undefined,
      boundChecks: bound,
      rootCauses,
      diagCommands,
      filePath,
    };
  });

  const nodeMap = new Map(nodes.map((n) => [n.id, n]));
  const edges: LabTopoEdge[] = bpEdges.map((e) => {
    const a = nodeMap.get(e.from);
    const b = nodeMap.get(e.to);
    const st: NodeHealth =
      a?.status === "down" || b?.status === "down"
        ? "down"
        : a?.status === "degraded" || b?.status === "degraded"
        ? "degraded"
        : "up";
    return {
      ...e,
      status: st,
      latencyMs: st === "down" ? 0 : st === "degraded" ? 310 : 4,
    };
  });

  const downNodes = nodes.filter((n) => n.status === "down").length;
  const degradedNodes = nodes.filter((n) => n.status === "degraded").length;
  const healthyNodes = nodes.filter((n) => n.status === "up").length;

  const phase: "broken" | "fixing" | "healthy" =
    viewMode === "after" || (allPassed && globalChaosNodes.size === 0)
      ? "healthy"
      : viewMode === "broken" || (!somePassed && (downNodes > 0 || !hasChecks))
      ? "broken"
      : downNodes > 0 || degradedNodes > 0
      ? "fixing"
      : "healthy";

  const httpCode =
    phase === "healthy" ? 200 : type === "rbac" ? 403 : type === "gateway" ? 503 : downNodes > 0 ? 503 : 207;

  const brokenItems: string[] = [];
  if (viewMode === "after") {
    brokenItems.push("All simulated faults cleared in post-fix preview.");
  } else {
    checks.filter((c) => !c.passed).forEach((c) => {
      brokenItems.push(`${c.desc}${c.message ? ` — ${c.message}` : ""}`);
    });
    if (badPod) brokenItems.push(`Live Pod ${badPod.name}: ${badPod.status} (${badPod.ready})`);
    matchingEvents.slice(0, 3).forEach((e) => brokenItems.push(`[${e.reason}] ${e.object}: ${e.message}`));
    if (globalTopo?.activeFault?.length) {
      globalTopo.activeFault.forEach((f) => brokenItems.push(`Chaos fault active: ${f}`));
    }
    if (brokenItems.length === 0 && !allPassed) {
      brokenItems.push("Run Check Task to bind live assertions, or inspect the staged manifests & pods.");
    }
  }

  const remediationItems: { label: string; command?: string; filePath?: string }[] = [];
  stagedFiles.slice(0, 4).forEach((fp) => {
    remediationItems.push({ label: `Edit ${fp.split("/").pop()}`, filePath: fp });
  });
  if (ns !== "default") {
    remediationItems.push({ label: `Inspect ${ns} workloads`, command: `kubectl get all,events -n ${ns}` });
  }
  if (type === "gateway") {
    remediationItems.push({ label: "Verify Gateway & HTTPRoute", command: `kubectl get gateway,httproute -n ${ns}` });
  } else if (type === "network") {
    remediationItems.push({ label: "Inspect NetworkPolicies", command: `kubectl get netpol -n ${ns} -o yaml` });
  } else if (type === "rbac") {
    if (params.pod && /securitycontext|runasnonroot|runasuser|privileged|seccomp|readonlyroot|capabilities/i.test(`${qDetail.title} ${qDetail.markdown}`)) {
      remediationItems.push({ label: `Inspect ${params.pod} securityContext`, command: `kubectl get pod ${params.pod} -n ${ns} -o jsonpath='{.spec.securityContext}'` });
    } else {
      remediationItems.push({ label: "Verify RBAC permissions", command: `kubectl auth can-i --list -n ${ns}` });
    }
  }

  const sortedForBoot = [...nodes]
    .filter((n) => n.id !== "untrusted")
    .sort((a, b) => a.bootOrder - b.bootOrder);

  const startupSequence: StartupStep[] = sortedForBoot.map((n, idx) => {
    let state: "done" | "active" | "blocked" = "blocked";
    if (viewMode === "after" || n.status === "up") state = "done";
    else if (n.status === "degraded") state = "active";
    else state = "blocked";
    return {
      order: idx + 1,
      nodeId: n.id,
      title: n.label,
      detail:
        state === "done"
          ? n.podSummary || "Healthy & serving traffic"
          : n.rootCauses[0] || "Waiting on remediation",
      state,
    };
  });

  const avgLatencyMs = Math.round(
    nodes.reduce((s, n) => s + n.latencyMs, 0) / Math.max(1, nodes.length)
  );
  const errorRatePct = Number(
    (nodes.reduce((s, n) => s + n.errorRatePct, 0) / Math.max(1, nodes.length)).toFixed(1)
  );

  return {
    archetype: type,
    archetypeLabel,
    phase,
    httpCode,
    avgLatencyMs,
    errorRatePct,
    healthyNodes,
    totalNodes: nodes.length,
    nodes,
    edges,
    brokenItems,
    remediationItems,
    startupSequence,
    matchingPods,
    matchingEvents,
    probeOrder,
  };
}
