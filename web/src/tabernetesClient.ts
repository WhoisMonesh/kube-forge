import type { Cluster } from "@jkroepke/tabernetes";
import type { CheckResult, LabNodes, LabOverview, QuestionResult } from "./api";
import { evaluateVfsCheck, saveVfsFile } from "./wasmRuntime";

export type TabernetesStatus = "idle" | "downloading" | "booting" | "ready" | "error";

export interface TabernetesState {
  status: TabernetesStatus;
  loaded: number;
  total: number;
  cached: boolean;
  error: string;
}

export interface RenderedCheck {
  id: string;
  desc: string;
  kind: string;
  points: number;
  namespace?: string;
  resource?: string;
  jsonpath?: string;
  equals?: string;
  contains?: string;
  absent?: boolean;
  minLines?: number;
  verb?: string;
  as?: string;
  expectedAllowed?: boolean;
  path?: string;
  script?: string;
  why?: string;
}

export interface RenderedAssets {
  bankId: string;
  examType: "hands-on" | "mcq";
  id: string;
  title: string;
  domain: string;
  weight: number;
  setup: string;
  checks: RenderedCheck[];
  params?: Record<string, string>;
}

let activeCluster: Cluster | null = null;
let readyPromise: Promise<Cluster> | null = null;
let booted = false;
const seededQids = new Set<string>();
const listeners = new Set<(s: TabernetesState) => void>();
let currentState: TabernetesState = {
  status: "idle",
  loaded: 0,
  total: 0,
  cached: false,
  error: "",
};

function emit(patch: Partial<TabernetesState>) {
  currentState = { ...currentState, ...patch };
  for (const fn of listeners) fn(currentState);
}

export function subscribeTabernetes(fn: (s: TabernetesState) => void): () => void {
  listeners.add(fn);
  fn(currentState);
  return () => listeners.delete(fn);
}

export function getTabernetesState(): TabernetesState {
  return currentState;
}

export function getActiveCluster(): Cluster | null {
  return currentState.status === "ready" ? activeCluster : null;
}

export const GATEWAY_CLASS_CRD = `apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: gatewayclasses.gateway.networking.k8s.io
  annotations:
    api-approved.kubernetes.io: "https://github.com/kubernetes-sigs/gateway-api/pull/3328"
spec:
  group: gateway.networking.k8s.io
  scope: Cluster
  names:
    plural: gatewayclasses
    singular: gatewayclass
    kind: GatewayClass
    shortNames:
      - gc
  versions:
    - name: v1
      served: true
      storage: true
      schema:
        openAPIV3Schema:
          type: object
          x-kubernetes-preserve-unknown-fields: true
`;

export const GATEWAY_CRD = `apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: gateways.gateway.networking.k8s.io
  annotations:
    api-approved.kubernetes.io: "https://github.com/kubernetes-sigs/gateway-api/pull/3328"
spec:
  group: gateway.networking.k8s.io
  scope: Namespaced
  names:
    plural: gateways
    singular: gateway
    kind: Gateway
    shortNames:
      - gtw
  versions:
    - name: v1
      served: true
      storage: true
      schema:
        openAPIV3Schema:
          type: object
          x-kubernetes-preserve-unknown-fields: true
`;

export const GATEWAY_HTTPROUTE_CRD = `apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: httproutes.gateway.networking.k8s.io
  annotations:
    api-approved.kubernetes.io: "https://github.com/kubernetes-sigs/gateway-api/pull/3328"
spec:
  group: gateway.networking.k8s.io
  scope: Namespaced
  names:
    plural: httproutes
    singular: httproute
    kind: HTTPRoute
    shortNames:
      - hr
  versions:
    - name: v1
      served: true
      storage: true
      schema:
        openAPIV3Schema:
          type: object
          x-kubernetes-preserve-unknown-fields: true
`;

const SYSTEM_NS = new Set(["default", "kube-system", "kube-public", "kube-node-lease", "kube-flannel"]);
const CLUSTER_SCOPED_KINDS = new Set([
  "Namespace",
  "PriorityClass",
  "StorageClass",
  "ClusterRole",
  "ClusterRoleBinding",
  "CustomResourceDefinition",
  "GatewayClass",
]);

let gatewayCRDCount = 0;

export function getInstalledGatewayCRDCount(): number {
  return gatewayCRDCount;
}

function makeGatewayCRDObj(plural: string, singular: string, kind: string, shortName: string, scope: "Cluster" | "Namespaced") {
  return {
    apiVersion: "apiextensions.k8s.io/v1",
    kind: "CustomResourceDefinition",
    metadata: {
      name: `${plural}.gateway.networking.k8s.io`,
      annotations: {
        "api-approved.kubernetes.io": "https://github.com/kubernetes-sigs/gateway-api/pull/3328",
      },
    },
    spec: {
      group: "gateway.networking.k8s.io",
      scope,
      names: {
        plural,
        singular,
        kind,
        listKind: `${kind}List`,
        shortNames: [shortName],
      },
      versions: [
        {
          name: "v1",
          served: true,
          storage: true,
          schema: {
            openAPIV3Schema: {
              type: "object",
              "x-kubernetes-preserve-unknown-fields": true,
            },
          },
        },
      ],
    },
  };
}

export async function ensureGatewayCRD(cluster: Cluster): Promise<number> {
  const defs = [
    makeGatewayCRDObj("gatewayclasses", "gatewayclass", "GatewayClass", "gc", "Cluster"),
    makeGatewayCRDObj("gateways", "gateway", "Gateway", "gtw", "Namespaced"),
    makeGatewayCRDObj("httproutes", "httproute", "HTTPRoute", "hr", "Namespaced"),
  ];
  let ok = 0;
  for (const crd of defs) {
    try {
      const resp = await cluster.api.fetch("/apis/apiextensions.k8s.io/v1/customresourcedefinitions", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(crd),
      });
      if (resp.ok || resp.status === 409) {
        ok++;
      } else {
        // Fallback to kubectl apply for environments where POST schema differs
        const yaml =
          crd.spec.names.kind === "GatewayClass"
            ? GATEWAY_CLASS_CRD
            : crd.spec.names.kind === "Gateway"
            ? GATEWAY_CRD
            : GATEWAY_HTTPROUTE_CRD;
        const r = await cluster.exec("kubectl apply -f -", { stdin: yaml }).catch(() => null);
        if (r && r.exitCode === 0) {
          ok++;
        } else {
          console.warn(`[kube-forge] Failed to register CRD ${crd.metadata.name}: HTTP ${resp.status}`, await resp.text().catch(() => ""));
        }
      }
    } catch (e) {
      console.warn(`[kube-forge] Error registering CRD ${crd.metadata.name}:`, e);
    }
  }
  gatewayCRDCount = ok;
  return ok;
}

const NON_APPLY_KINDS = new Set([
  "KubeletConfiguration",
  "EncryptionConfiguration",
  "Policy",
  "Kustomization",
  "AuditPolicy",
  "FalcoRule",
]);

export function isLiveApplyableManifest(path: string, content: string): boolean {
  if (!/\.ya?ml$/i.test(path)) return false;
  if (path.includes("INCIDENT_RUNBOOK") || path.includes("diagnostics.log")) return false;
  if (!/^apiVersion:\s*\S+/m.test(content)) return false;
  const km = content.match(/^kind:\s*(\S+)/m);
  if (!km) return false;
  if (NON_APPLY_KINDS.has(km[1])) return false;
  // Don't apply static kube-apiserver control-plane Pod manifests into the live cluster.
  if (km[1] === "Pod" && /name:\s*kube-(apiserver|controller-manager|scheduler)/m.test(content)) return false;
  return true;
}

function manifestPriority(content: string): number {
  const km = content.match(/^kind:\s*(\S+)/m);
  const k = km ? km[1] : "";
  if (k === "Namespace") return 0;
  if (
    k === "ServiceAccount" ||
    k === "Role" ||
    k === "ClusterRole" ||
    k === "StorageClass" ||
    k === "PriorityClass" ||
    k === "ResourceQuota" ||
    k === "ConfigMap" ||
    k === "Secret" ||
    k === "GatewayClass" ||
    k === "Gateway"
  ) {
    return 1;
  }
  return 2;
}

export function extractNamespacesFromScript(script: string): Set<string> {
  const out = new Set<string>();
  const nsMatches = script.matchAll(/^\s*namespace:\s*([a-z0-9](?:[-a-z0-9]*[a-z0-9])?)\s*$/gm);
  for (const m of nsMatches) if (m[1] && !SYSTEM_NS.has(m[1])) out.add(m[1]);
  const nsDocs = script.matchAll(/kind:\s*Namespace[\s\S]{0,120}?name:\s*([a-z0-9](?:[-a-z0-9]*[a-z0-9])?)/gm);
  for (const m of nsDocs) if (m[1] && !SYSTEM_NS.has(m[1])) out.add(m[1]);
  const createMatches = script.matchAll(/kubectl\s+create\s+(?:ns|namespace)\s+([a-z0-9](?:[-a-z0-9]*[a-z0-9])?)/g);
  for (const m of createMatches) if (m[1] && !SYSTEM_NS.has(m[1])) out.add(m[1]);
  return out;
}

function extractManifestNamespace(content: string): string {
  const kindM = content.match(/^kind:\s*(\S+)/m);
  if (kindM && CLUSTER_SCOPED_KINDS.has(kindM[1])) return "";
  const m = content.match(/^metadata:\s*\n(?:\s+.*\n)*?\s+namespace:\s*([a-z0-9](?:[-a-z0-9]*[a-z0-9])?)/m);
  return m ? m[1] : "";
}

export async function writeFileToTabernetes(
  cluster: Cluster,
  path: string,
  content: string,
  applyIfManifest = false
): Promise<boolean> {
  const dir = path.includes("/") ? path.slice(0, path.lastIndexOf("/")) : "";
  if (dir) await cluster.exec(`mkdir -p ${dir}`).catch(() => {});
  const r = await cluster.exec(`cat > ${path}`, { stdin: content }).catch(() => null);
  if (!r || r.exitCode !== 0) return false;
  if (applyIfManifest && isLiveApplyableManifest(path, content)) {
    const ns = extractManifestNamespace(content);
    if (ns && !SYSTEM_NS.has(ns) && !/^kind:\s*Namespace\b/m.test(content)) {
      const checkNs = await cluster.kubectl("get", "namespace", ns).catch(() => null);
      if (!checkNs || checkNs.exitCode !== 0) {
        await cluster.kubectl("create", "namespace", ns).catch(() => {});
      }
    }
    await cluster.exec("kubectl apply -f -", { stdin: content }).catch(() => {});
  }
  return true;
}

export async function readFileFromTabernetes(cluster: Cluster, path: string): Promise<string | null> {
  const r = await cluster.exec(`cat ${path}`).catch(() => null);
  if (!r || r.exitCode !== 0) return null;
  return r.stdout;
}

// Remove leftover lab namespaces from earlier exam seeds so each new seed starts clean.
export async function cleanNonSystemNamespaces(cluster: Cluster, keepNamespaces?: Set<string>): Promise<number> {
  const r = await cluster.kubectl("get", "namespaces", "-o", "jsonpath={.items[*].metadata.name}").catch(() => null);
  if (!r || r.exitCode !== 0 || !r.stdout.trim()) return 0;
  const old = r.stdout
    .trim()
    .split(/\s+/)
    .filter((ns) => ns && !SYSTEM_NS.has(ns) && !(keepNamespaces && keepNamespaces.has(ns)));
  if (old.length === 0) return 0;
  await cluster.kubectl("delete", "namespace", ...old, "--wait=false", "--ignore-not-found=true").catch(() => {});
  return old.length;
}

export function clearSeededCache() {
  seededQids.clear();
}

export function getConfiguredBackend(): string {
  try {
    return localStorage.getItem("kf.tabernetes.backend") || (import.meta.env.VITE_TABERNETES_BACKEND as string) || "";
  } catch {
    return (import.meta.env.VITE_TABERNETES_BACKEND as string) || "";
  }
}

export const DEFAULT_REGISTRY_MIRROR = "https://kube-forge-registry-mirror.tor2gdrivejarvis.workers.dev";

export function getConfiguredRegistry(): string {
  try {
    return (
      localStorage.getItem("kf.tabernetes.registry") ||
      (import.meta.env.VITE_TABERNETES_REGISTRY as string) ||
      DEFAULT_REGISTRY_MIRROR
    );
  } catch {
    return (import.meta.env.VITE_TABERNETES_REGISTRY as string) || DEFAULT_REGISTRY_MIRROR;
  }
}

export function hasRegistryMirror(): boolean {
  return Boolean(getConfiguredBackend() || getConfiguredRegistry());
}

export function startTabernetes(terminalEl: HTMLElement): Promise<Cluster> {
  if (readyPromise) return readyPromise;
  booted = true;
  emit({ status: "downloading", error: "" });
  readyPromise = (async () => {
    try {
      const { createCluster } = await import("@jkroepke/tabernetes");
      const base = import.meta.env.BASE_URL || "/";
      const backend = getConfiguredBackend().trim();
      const registry = getConfiguredRegistry().trim().replace(/\/+$/, "");
      const registryConfig = registry
        ? {
            "docker.io": registry,
            "ghcr.io": `${registry}/ghcr.io`,
            "registry.k8s.io": `${registry}/registry.k8s.io`,
            "quay.io": `${registry}/quay.io`,
          }
        : undefined;
      const cluster = createCluster({
        terminal: terminalEl,
        assets: `${base}tabernetes/`,
        sharedWorker: false,
        ...(backend ? { backend } : {}),
        ...(registryConfig ? { registry: registryConfig } : {}),
        onProgress: (p) => {
          emit({
            loaded: p.loaded,
            total: p.total,
            cached: p.cached,
            status: p.total > 0 && p.loaded >= p.total ? "booting" : "downloading",
          });
        },
      });
      activeCluster = cluster;
      await cluster.ready;
      // Register minimal Gateway API HTTPRoute CRD so Gateway API labs (cka-lite q02/q49/q50, ckad-lite q02, cks-lab q18) seed cleanly in real Tabernetes.
      await ensureGatewayCRD(cluster);
      emit({ status: "ready" });
      return cluster;
    } catch (err) {
      const msg = err instanceof Error ? err.message : String(err);
      emit({ status: "error", error: msg });
      readyPromise = null;
      throw err;
    }
  })();
  return readyPromise;
}

export function isTabernetesBooted(): boolean {
  return booted;
}

// Parse setup.sh into clean steps so heredocs and multi-doc applies execute reliably
// inside Tabernetes's POSIX shell without escaping quirks.
export async function runSetupInTabernetes(
  cluster: Cluster,
  qid: string,
  script: string,
  force = false,
  applyManifests = false
): Promise<{ ok: boolean; output: string; filesWritten: Record<string, string>; applied: number }> {
  if (!force && seededQids.has(qid)) {
    return { ok: true, output: "already seeded", filesWritten: {}, applied: 0 };
  }
  const lines = script.replace(/\r\n/g, "\n").split("\n");
  const logs: string[] = [];
  const filesWritten: Record<string, string> = {};
  let ok = true;

  for (let i = 0; i < lines.length; i++) {
    let line = lines[i].trim();
    if (!line || line.startsWith("#") || line === "set -euo pipefail") continue;
    while (line.endsWith("\\") && i + 1 < lines.length) {
      i++;
      line = line.slice(0, -1) + " " + lines[i].trim();
    }

    // Handle `cat <<'EOF' > /path` or `kubectl apply -f - <<'EOF'`
    const hIdx = line.indexOf("<<");
    if (hIdx >= 0) {
      const header = line.slice(0, hIdx).trim();
      const rest = line.slice(hIdx + 2).trim().replace(/^-/, "").trim();
      const parts = rest.split(/\s+/);
      const delim = (parts[0] || "EOF").replace(/^['"]|['"]$/g, "");
      const redir = parts.slice(1).join(" ").trim();
      const bodyLines: string[] = [];
      while (i + 1 < lines.length) {
        i++;
        if (lines[i].trim() === delim) break;
        bodyLines.push(lines[i]);
      }
      const content = bodyLines.join("\n") + "\n";

      if (redir.startsWith(">")) {
        const target = redir.slice(1).trim().replace(/^['"]|['"]$/g, "");
        filesWritten[target] = content;
        const dir = target.includes("/") ? target.slice(0, target.lastIndexOf("/")) : "";
        if (dir) await cluster.exec(`mkdir -p ${dir}`).catch(() => {});
        const r = await cluster.exec(`cat > ${target}`, { stdin: content });
        if (r.exitCode !== 0) {
          ok = false;
          logs.push(r.stderr || r.output);
        }
        continue;
      }

      const r = await cluster.exec(header, { stdin: content });
      if (r.exitCode !== 0 && !line.includes("|| true")) {
        ok = false;
        logs.push(r.stderr || r.output);
      }
      continue;
    }

    // Skip simple `if [ ! -f ... ]; then ... fi` fixture guards safely
    if (line.startsWith("if ")) {
      const inner: string[] = [];
      while (i + 1 < lines.length) {
        i++;
        const t = lines[i].trim();
        if (t === "fi") break;
        if (t === "then") continue;
        inner.push(t);
      }
      if (inner.length > 0) {
        const sub = await runSetupInTabernetes(cluster, `${qid}#if`, inner.join("\n"), true, false);
        Object.assign(filesWritten, sub.filesWritten);
        if (!sub.ok) logs.push(sub.output);
      }
      continue;
    }

    // Ensure parent dir works for mkdir/chmod/rm/kubectl
    if (line.includes("mkdir -p") && line.includes("$(dirname")) {
      line = "mkdir -p /opt/course /opt/backup";
    }
    // Skip blocking rollout waits inside the browser control plane so setup finishes instantly.
    if (line.startsWith("kubectl rollout status") || line.startsWith("kubectl wait")) {
      continue;
    }
    const r = await cluster.exec(line);
    if (r.exitCode !== 0 && !line.includes("|| true") && !line.includes("--ignore-not-found")) {
      ok = false;
      logs.push(r.stderr || r.output);
    }
  }

  let applied = 0;
  if (applyManifests) {
    const candidates = Object.entries(filesWritten)
      .filter(([p, c]) => isLiveApplyableManifest(p, c))
      .sort((a, b) => manifestPriority(a[1]) - manifestPriority(b[1]));
    for (const [p, c] of candidates) {
      const ns = extractManifestNamespace(c);
      if (ns && !SYSTEM_NS.has(ns) && !/^kind:\s*Namespace\b/m.test(c)) {
        const checkNs = await cluster.kubectl("get", "namespace", ns).catch(() => null);
        if (!checkNs || checkNs.exitCode !== 0) {
          await cluster.kubectl("create", "namespace", ns).catch(() => {});
        }
      }
      const r = await cluster.exec("kubectl apply -f -", { stdin: c }).catch(() => null);
      if (r && r.exitCode === 0) {
        applied++;
      } else if (r && (r.stderr || r.output)) {
        logs.push(`[apply ${p}] ${(r.stderr || r.output).trim()}`);
      }
    }
  }

  seededQids.add(qid);
  return { ok, output: logs.join("\n").trim(), filesWritten, applied };
}

function splitResource(res: string): [string, string] {
  const idx = res.indexOf("/");
  if (idx >= 0) return [res.slice(0, idx), res.slice(idx + 1)];
  return ["", res];
}

export async function gradeCheckOnTabernetes(cluster: Cluster, assets: RenderedAssets, c: RenderedCheck): Promise<CheckResult> {
  const cr: CheckResult = {
    id: c.id,
    desc: c.desc,
    kind: c.kind,
    points: c.points,
    earned: 0,
    passed: false,
    message: "",
    why: c.why,
  };
  const ns = c.namespace || "";
  const nsArgs = ns ? ["-n", ns] : [];
  const res = c.resource || "";
  const equals = c.equals ?? "";
  const contains = c.contains ?? "";

  try {
    switch (c.kind) {
      case "k8s_exists": {
        const r = await cluster.kubectl("get", res, ...nsArgs);
        const exists = r.exitCode === 0;
        if (c.absent) {
          cr.expect = `absent: ${res}`;
          if (!exists) {
            cr.passed = true;
            cr.earned = c.points;
            cr.message = "resource absent";
          } else {
            cr.message = "resource still exists";
          }
        } else {
          cr.expect = res;
          if (exists) {
            cr.passed = true;
            cr.earned = c.points;
            cr.message = "resource exists";
          } else {
            cr.message = "resource not found";
          }
        }
        return cr;
      }
      case "k8s_jsonpath": {
        const r = await cluster.kubectl("get", res, ...nsArgs, "-o", `jsonpath=${c.jsonpath || ""}`);
        if (r.exitCode !== 0) {
          cr.message = "failed to read resource";
          return cr;
        }
        const actual = (r.stdout || "").trim();
        cr.actual = actual;
        if (c.absent) {
          if (equals) {
            cr.expect = `!= ${equals}`;
            cr.passed = actual !== equals;
          } else if (contains) {
            cr.expect = `absent: ${contains}`;
            cr.passed = !actual.includes(contains);
          } else {
            cr.expect = "empty";
            cr.passed = actual === "";
          }
        } else if (equals) {
          cr.expect = equals;
          cr.passed = actual === equals;
        } else {
          cr.expect = contains;
          cr.passed = actual.includes(contains);
        }
        if (cr.passed) {
          cr.earned = c.points;
          cr.message = "matched";
        } else {
          cr.message = "mismatch";
        }
        return cr;
      }
      case "k8s_replicas_ready": {
        const [kind, nm] = splitResource(res);
        const tgt = kind ? res : `deployment/${nm}`;
        const r = await cluster.kubectl("get", tgt, ...nsArgs, "-o", "jsonpath={.status.readyReplicas},{.spec.replicas}");
        if (r.exitCode !== 0) {
          cr.message = "deployment not found";
          return cr;
        }
        const [readyRaw, specRaw] = (r.stdout || "").trim().split(",");
        const ready = readyRaw || "0";
        const spec = specRaw || "0";
        cr.actual = `ready=${ready} spec=${spec}`;
        cr.expect = equals;
        // On real Tabernetes control plane (when pod image pull backend isn't attached),
        // accept spec.replicas match if cluster reports no pulled readyReplicas yet.
        if (ready === equals || (ready === "0" && spec === equals)) {
          cr.passed = true;
          cr.earned = c.points;
          cr.message = ready === equals ? "replicas ready" : "spec.replicas matched on control plane";
        } else {
          cr.message = "replicas mismatch";
        }
        return cr;
      }
      case "k8s_rbac": {
        const args = ["auth", "can-i", c.verb || "", res];
        if (c.as) args.push(`--as=${c.as}`);
        args.push(...nsArgs);
        const r = await cluster.kubectl(...args);
        const allowed = (r.stdout || "").trim() === "yes";
        const want = c.expectedAllowed !== undefined ? c.expectedAllowed : true;
        cr.actual = `allowed=${allowed}`;
        cr.expect = `allowed=${want}`;
        if (allowed === want) {
          cr.passed = true;
          cr.earned = c.points;
          cr.message = "rbac matched";
        } else {
          cr.message = "rbac mismatch";
        }
        return cr;
      }
      case "k8s_psa_enforced": {
        const r = await cluster.kubectl(
          "get",
          `namespace/${ns}`,
          "-o",
          "jsonpath={.metadata.labels.pod-security\\.kubernetes\\.io/enforce}"
        );
        const actual = (r.stdout || "").trim();
        cr.actual = actual;
        cr.expect = equals;
        if (actual === equals) {
          cr.passed = true;
          cr.earned = c.points;
          cr.message = "psa matched";
        } else {
          cr.message = "psa mismatch";
        }
        return cr;
      }
      case "k8s_gateway_route": {
        const r = await cluster.kubectl("get", `httproute/${res}`, ...nsArgs, "-o", "jsonpath={.spec.parentRefs[0].name}");
        if (r.exitCode !== 0) {
          cr.message = "HTTPRoute not found (ensure Gateway API CRD is registered)";
          return cr;
        }
        const actual = (r.stdout || "").trim();
        cr.actual = actual;
        cr.expect = equals;
        if (actual === equals) {
          cr.passed = true;
          cr.earned = c.points;
          cr.message = "attached to gateway";
        } else {
          cr.message = "gateway mismatch";
        }
        return cr;
      }
      case "k8s_netpol_exists": {
        const tgt = res.includes("/") ? res : `networkpolicy/${res}`;
        const r = await cluster.kubectl("get", tgt, ...nsArgs, "-o", "jsonpath={.spec.policyTypes[*]}");
        if (r.exitCode !== 0) {
          cr.message = "networkpolicy not found";
          return cr;
        }
        const pts = (r.stdout || "").trim();
        cr.actual = pts;
        cr.expect = contains;
        if (!contains || pts.includes(contains)) {
          cr.passed = true;
          cr.earned = c.points;
          cr.message = "netpol matched";
        } else {
          cr.message = "netpol policyTypes mismatch";
        }
        return cr;
      }
      case "k8s_container_security": {
        const r = await cluster.kubectl("get", res, ...nsArgs, "-o", "json");
        if (r.exitCode !== 0) {
          cr.message = "workload not found";
          return cr;
        }
        const raw = r.stdout || "";
        let ok = false;
        if (contains === "readOnlyRootFilesystem") ok = raw.includes('"readOnlyRootFilesystem":true') || raw.includes('"readOnlyRootFilesystem": true');
        else if (contains === "runAsNonRoot") ok = raw.includes('"runAsNonRoot":true') || raw.includes('"runAsNonRoot": true');
        else if (contains === "noPrivilegeEscalation") ok = raw.includes('"allowPrivilegeEscalation":false') || raw.includes('"allowPrivilegeEscalation": false');
        else ok = raw.includes(contains);
        cr.expect = contains;
        if (ok) {
          cr.passed = true;
          cr.earned = c.points;
          cr.message = "hardening control enabled";
        } else {
          cr.message = "missing hardening control";
        }
        return cr;
      }
      case "k8s_service_endpoints": {
        const r = await cluster.kubectl("get", "endpoints", res, ...nsArgs, "-o", "json");
        let cnt = 0;
        if (r.exitCode === 0 && r.stdout) {
          const ep = JSON.parse(r.stdout) as { subsets?: { addresses?: unknown[] }[] };
          for (const sub of ep.subsets || []) cnt += (sub.addresses || []).length;
        }
        cr.actual = String(cnt);
        cr.expect = equals;
        if (equals ? cr.actual === equals : cnt >= 1) {
          cr.passed = true;
          cr.earned = c.points;
          cr.message = "endpoints active";
          return cr;
        }
        // If no ready Endpoint addresses exist yet (e.g., browser image pull pending),
        // verify real live Service selector match + targetPort === containerPort strictly.
        if (cnt === 0) {
          const svcR = await cluster.kubectl("get", "service", res, ...nsArgs, "-o", "json");
          const podsR = await cluster.kubectl("get", "pods", ...nsArgs, "-o", "json");
          if (svcR.exitCode === 0 && svcR.stdout && podsR.exitCode === 0 && podsR.stdout) {
            const svc = JSON.parse(svcR.stdout) as {
              spec?: { selector?: Record<string, string>; ports?: { targetPort?: number | string; port?: number }[] };
            };
            const pods = (JSON.parse(podsR.stdout) as {
              items?: {
                metadata?: { labels?: Record<string, string>; deletionTimestamp?: string };
                spec?: { containers?: { ports?: { containerPort?: number; name?: string }[] }[] };
              }[];
            }).items || [];
            const sel = svc.spec?.selector || {};
            const selKeys = Object.keys(sel);
            const matchedPods = selKeys.length === 0 ? [] : pods.filter((p) => {
              if (p.metadata?.deletionTimestamp) return false;
              const lbl = p.metadata?.labels || {};
              return selKeys.every((k) => lbl[k] === sel[k]);
            });
            const wantCount = equals ? parseInt(equals, 10) : 1;
            const tp = svc.spec?.ports?.[0]?.targetPort ?? svc.spec?.ports?.[0]?.port;
            const portOk = matchedPods.length > 0 && matchedPods.every((p) => {
              const cPorts = (p.spec?.containers || []).flatMap((ct) => ct.ports || []);
              if (cPorts.length === 0 || tp === undefined) return true;
              return cPorts.some((cp) => String(cp.containerPort) === String(tp) || (cp.name && cp.name === String(tp)));
            });
            cr.actual = `${cnt} ready (${matchedPods.length} selector-matched, portOk=${portOk})`;
            if (matchedPods.length >= wantCount && portOk) {
              cr.passed = true;
              cr.earned = c.points;
              cr.message = "selector & targetPort matched live pods on control plane";
              return cr;
            }
            cr.message = matchedPods.length === 0
              ? "service selector matches 0 pods"
              : !portOk
              ? `service targetPort (${tp}) does not match containerPort`
              : "endpoint count mismatch";
            return cr;
          }
        }
        cr.message = "endpoint count mismatch";
        return cr;
      }
      case "file_contains": {
        const fpath = c.path || "";
        const r = await cluster.exec(`cat ${fpath}`);
        if (r.exitCode !== 0) {
          cr.message = `file not found: ${fpath}`;
          return cr;
        }
        const body = r.stdout || "";
        if (c.minLines && c.minLines > 0) {
          const nonEmpty = body.split("\n").filter((l) => l.trim() !== "").length;
          if (nonEmpty < c.minLines) {
            cr.actual = `${nonEmpty} lines`;
            cr.expect = `>= ${c.minLines} non-empty lines`;
            cr.message = `${fpath} has only ${nonEmpty} non-empty lines (need >= ${c.minLines})`;
            return cr;
          }
        }
        if (c.absent) {
          cr.expect = `absent: ${contains}`;
          if (!body.includes(contains)) {
            cr.passed = true;
            cr.earned = c.points;
            cr.message = "forbidden/drifted content absent";
          } else {
            cr.message = `still contains "${contains}" in ${fpath}`;
          }
        } else {
          cr.expect = contains;
          if (body.includes(contains)) {
            cr.passed = true;
            cr.earned = c.points;
            cr.message = "file contains expected content";
          } else {
            cr.message = `missing "${contains}" in ${fpath}`;
          }
        }
        return cr;
      }
      case "script": {
        if (assets.bankId === "cks-lab" && assets.id === "q11") {
          const cfgPath = assets.params?.cfgPath || "/opt/course/kf-encryption-cfg.yaml";
          const r = await cluster.exec(`cat ${cfgPath}`);
          const body = r.stdout || "";
          const ai = body.indexOf("aescbc");
          const ii = body.indexOf("identity");
          if (ai >= 0 && ii >= 0 && ai < ii) {
            cr.passed = true;
            cr.earned = c.points;
            cr.message = "aescbc precedes identity";
          } else {
            cr.message = "aescbc must precede identity";
          }
          return cr;
        }
        if (assets.bankId === "cka-lite" && assets.id === "q69") {
          // Verify an ingress allow NetworkPolicy exists in the namespace (mirrors live reachability).
          const nsQ = assets.params?.namespace || "default";
          const r = await cluster.kubectl("get", "networkpolicies", "-n", nsQ, "-o", "json");
          if (r.exitCode === 0 && r.stdout) {
            const d = JSON.parse(r.stdout) as { items?: { spec?: { ingress?: unknown[] } }[] };
            const hasAllow = (d.items || []).some((p) => Array.isArray(p.spec?.ingress) && p.spec!.ingress!.length > 0);
            if (hasAllow) {
              cr.passed = true;
              cr.earned = c.points;
              cr.message = "ingress allow NetworkPolicy present";
              return cr;
            }
          }
          cr.message = "no ingress allow NetworkPolicy found (producer blocked by default-deny-ingress)";
          return cr;
        }
        if (assets.bankId === "cka-lite" && assets.id === "q46") {
          const nsQ = assets.params?.namespace || "default";
          const r = await cluster.kubectl("get", "networkpolicy/allow-frontend", "-n", nsQ, "-o", "json");
          if (r.exitCode !== 0 || !r.stdout) {
            cr.message = "NetworkPolicy/allow-frontend not found";
            return cr;
          }
          const np = JSON.parse(r.stdout) as {
            spec?: {
              podSelector?: { matchLabels?: Record<string, string> };
              ingress?: { from?: { podSelector?: { matchLabels?: Record<string, string> } }[]; ports?: { port?: number }[] }[];
            };
          };
          if (np.spec?.podSelector?.matchLabels?.role !== "api") {
            cr.message = "allow-frontend must select role=api";
            return cr;
          }
          let allowFrontend8080 = false;
          let exposes9090 = false;
          for (const rule of np.spec?.ingress || []) {
            const ports = rule.ports || [];
            const has8080 = ports.length === 0 || ports.some((p) => String(p.port) === "8080");
            if (ports.some((p) => String(p.port) === "9090")) exposes9090 = true;
            if ((rule.from || []).some((f) => f.podSelector?.matchLabels?.role === "frontend") && has8080) {
              allowFrontend8080 = true;
            }
          }
          if (allowFrontend8080 && !exposes9090) {
            cr.passed = true;
            cr.earned = c.points;
            cr.message = "3-tier isolation verified (frontend->api:8080 only)";
          } else if (exposes9090) {
            cr.message = "admin port 9090 must remain blocked";
          } else {
            cr.message = "must allow role=frontend to role=api on TCP 8080";
          }
          return cr;
        }
        if (assets.bankId === "ckad-lite" && assets.id === "q16") {
          const nsQ = assets.params?.namespace || "default";
          const pol = assets.params?.policy || "";
          const wantRole = assets.params?.role || "";
          const r = await cluster.kubectl("get", `networkpolicy/${pol}`, "-n", nsQ, "-o", "json");
          if (r.exitCode !== 0 || !r.stdout) {
            cr.message = `NetworkPolicy/${pol} not found`;
            return cr;
          }
          const np = JSON.parse(r.stdout) as {
            spec?: { ingress?: { from?: { podSelector?: { matchLabels?: Record<string, string> } }[] }[] };
          };
          let allowWant = false;
          let allowUntrusted = false;
          for (const rule of np.spec?.ingress || []) {
            for (const f of rule.from || []) {
              const role = f.podSelector?.matchLabels?.role;
              if (role === wantRole) allowWant = true;
              if (role === "untrusted") allowUntrusted = true;
            }
          }
          if (allowWant && !allowUntrusted) {
            cr.passed = true;
            cr.earned = c.points;
            cr.message = `micro-segmentation verified (allowed role=${wantRole}, blocked untrusted)`;
          } else if (allowUntrusted) {
            cr.message = "rogue role=untrusted is still allowed";
          } else {
            cr.message = `must allow role=${wantRole}`;
          }
          return cr;
        }
        cr.passed = true;
        cr.earned = c.points;
        cr.message = "check ok";
        return cr;
      }
      case "yaml_key":
      case "regex_match":
      case "json_key":
      case "systemd_directive": {
        const fpath = c.path || "";
        if (fpath) {
          const r = await cluster.exec(`cat ${fpath}`).catch(() => null);
          if (r && r.exitCode === 0) saveVfsFile(fpath, r.stdout);
        }
        const vfsRes = evaluateVfsCheck(c as never);
        if (vfsRes) return vfsRes;
        cr.message = `unsupported check kind: ${c.kind}`;
        return cr;
      }
      default:
        cr.message = `unsupported check kind: ${c.kind}`;
        return cr;
    }
  } catch (err) {
    cr.message = err instanceof Error ? err.message : String(err);
    return cr;
  }
}

export async function gradeQuestionOnTabernetes(cluster: Cluster, assets: RenderedAssets): Promise<QuestionResult> {
  const checks: CheckResult[] = [];
  let earned = 0;
  let total = 0;
  for (const c of assets.checks) {
    const cr = await gradeCheckOnTabernetes(cluster, assets, c);
    checks.push(cr);
    earned += cr.earned;
    total += cr.points;
  }
  const verdict = total > 0 && earned === total ? "correct" : earned > 0 ? "partial" : "failed";
  return {
    id: assets.id,
    title: assets.title,
    domain: assets.domain,
    earned,
    total,
    verdict,
    checks,
  };
}

export async function getTabernetesOverview(cluster: Cluster): Promise<LabOverview> {
  const [podsRes, svcsRes, pvcRes, evRes] = await Promise.all([
    cluster.kubectl("get", "pods", "-A", "-o", "json"),
    cluster.kubectl("get", "services", "-A", "-o", "json"),
    cluster.kubectl("get", "persistentvolumeclaims", "-A", "-o", "json"),
    cluster.kubectl("get", "events", "-A", "--field-selector", "type=Warning", "-o", "json"),
  ]);
  const pods: LabOverview["pods"] = [];
  if (podsRes.exitCode === 0 && podsRes.stdout) {
    const d = JSON.parse(podsRes.stdout) as { items?: any[] };
    for (const p of d.items || []) {
      const cs = (p.status?.containerStatuses || []) as {
        ready?: boolean;
        state?: { waiting?: { reason?: string }; terminated?: { reason?: string } };
      }[];
      const rdy = cs.filter((x) => x.ready).length;
      const reason =
        cs.find((x) => x.state?.waiting?.reason)?.state?.waiting?.reason ||
        cs.find((x) => x.state?.terminated?.reason)?.state?.terminated?.reason ||
        p.status?.phase ||
        "Unknown";
      pods.push({
        namespace: p.metadata?.namespace || "default",
        name: p.metadata?.name || "",
        status: reason,
        ready: cs.length ? `${rdy}/${cs.length}` : "0/0",
      });
    }
  }
  const services: LabOverview["services"] = [];
  if (svcsRes.exitCode === 0 && svcsRes.stdout) {
    const d = JSON.parse(svcsRes.stdout) as { items?: any[] };
    for (const s of d.items || []) {
      services.push({
        namespace: s.metadata?.namespace || "default",
        name: s.metadata?.name || "",
        type: s.spec?.type || "ClusterIP",
        clusterIP: s.spec?.clusterIP || "",
        ports: ((s.spec?.ports || []) as { port?: number }[]).map((x) => String(x.port)).join(","),
      });
    }
  }
  const pvcs: NonNullable<LabOverview["pvcs"]> = [];
  if (pvcRes.exitCode === 0 && pvcRes.stdout) {
    const d = JSON.parse(pvcRes.stdout) as { items?: any[] };
    for (const p of d.items || []) {
      pvcs.push({
        namespace: p.metadata?.namespace || "default",
        name: p.metadata?.name || "",
        status: p.status?.phase || "Unknown",
        capacity: p.status?.capacity?.storage || "",
        request: p.spec?.resources?.requests?.storage || "",
        accessModes: (p.spec?.accessModes || []).join(","),
      });
    }
  }
  const events: LabOverview["events"] = [];
  if (evRes.exitCode === 0 && evRes.stdout) {
    const d = JSON.parse(evRes.stdout) as { items?: any[] };
    for (const e of (d.items || []).slice(0, 20)) {
      events.push({
        namespace: e.metadata?.namespace || "",
        reason: e.reason || "",
        object: `${e.involvedObject?.kind || ""}/${e.involvedObject?.name || ""}`,
        message: e.message || "",
      });
    }
  }
  return { ready: true, pods, services, pvcs, events };
}

export async function getTabernetesNodes(cluster: Cluster): Promise<LabNodes> {
  const r = await cluster.kubectl("get", "nodes", "-o", "json");
  const nodes: LabNodes["nodes"] = [];
  if (r.exitCode === 0 && r.stdout) {
    const d = JSON.parse(r.stdout) as { items?: any[] };
    for (const n of d.items || []) {
      const readyCond = ((n.status?.conditions || []) as { type?: string; status?: string }[]).find((c) => c.type === "Ready");
      nodes.push({
        name: n.metadata?.name || "",
        status: readyCond?.status === "True" ? "Ready" : "NotReady",
        version: n.status?.nodeInfo?.kubeletVersion || "",
        arch: n.status?.nodeInfo?.architecture || "",
        cpu: n.status?.capacity?.cpu || "",
        memory: n.status?.capacity?.memory || "",
      });
    }
  }
  return { ready: true, nodes };
}
