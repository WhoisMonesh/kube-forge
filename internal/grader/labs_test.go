package grader_test

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"kube-forge/internal/bank"
	"kube-forge/internal/grader"
)

// fakeKubectlPy is a stateful, YAML-aware mock kubectl backed by a JSON file
// pointed to by FAKE_K8S_STATE so all 140 hands-on labs can be verified offline
// in CI with strict 3-phase checks (pre-check fails, solution exits 0, post-check 100%).
const fakeKubectlPy = `#!/usr/bin/env python3
import base64
import copy
import json
import os
import re
import sys

STATE_PATH = os.environ["FAKE_K8S_STATE"]

KIND_MAP = {
    "ns": "Namespace", "namespace": "Namespace", "namespaces": "Namespace",
    "node": "Node", "nodes": "Node",
    "sa": "ServiceAccount", "serviceaccount": "ServiceAccount", "serviceaccounts": "ServiceAccount",
    "pod": "Pod", "pods": "Pod", "po": "Pod",
    "deploy": "Deployment", "deployment": "Deployment", "deployments": "Deployment", "deployments.apps": "Deployment",
    "ds": "DaemonSet", "daemonset": "DaemonSet", "daemonsets": "DaemonSet",
    "sts": "StatefulSet", "statefulset": "StatefulSet", "statefulsets": "StatefulSet",
    "svc": "Service", "service": "Service", "services": "Service",
    "ep": "Endpoints", "endpoints": "Endpoints",
    "cm": "ConfigMap", "configmap": "ConfigMap", "configmaps": "ConfigMap",
    "secret": "Secret", "secrets": "Secret",
    "pvc": "PersistentVolumeClaim", "persistentvolumeclaim": "PersistentVolumeClaim", "persistentvolumeclaims": "PersistentVolumeClaim",
    "pv": "PersistentVolume", "persistentvolume": "PersistentVolume", "persistentvolumes": "PersistentVolume",
    "sc": "StorageClass", "storageclass": "StorageClass", "storageclasses": "StorageClass",
    "netpol": "NetworkPolicy", "networkpolicy": "NetworkPolicy", "networkpolicies": "NetworkPolicy",
    "role": "Role", "roles": "Role",
    "rolebinding": "RoleBinding", "rolebindings": "RoleBinding",
    "clusterrole": "ClusterRole", "clusterroles": "ClusterRole",
    "clusterrolebinding": "ClusterRoleBinding", "clusterrolebindings": "ClusterRoleBinding",
    "hpa": "HorizontalPodAutoscaler", "horizontalpodautoscaler": "HorizontalPodAutoscaler",
    "rq": "ResourceQuota", "resourcequota": "ResourceQuota", "resourcequotas": "ResourceQuota",
    "lr": "LimitRange", "limitrange": "LimitRange", "limitranges": "LimitRange",
    "pc": "PriorityClass", "priorityclass": "PriorityClass", "priorityclasses": "PriorityClass",
    "pdb": "PodDisruptionBudget", "poddisruptionbudget": "PodDisruptionBudget",
    "crd": "CustomResourceDefinition", "customresourcedefinition": "CustomResourceDefinition",
    "cj": "CronJob", "cronjob": "CronJob", "cronjobs": "CronJob",
    "job": "Job", "jobs": "Job",
    "httproute": "HTTPRoute", "httproutes": "HTTPRoute",
}

CLUSTER_SCOPED = {
    "Namespace", "Node", "PersistentVolume", "StorageClass",
    "ClusterRole", "ClusterRoleBinding", "PriorityClass", "CustomResourceDefinition",
}

def canon_kind(k):
    kl = k.lower().strip()
    if kl in KIND_MAP:
        return KIND_MAP[kl]
    return k

def load_state():
    if os.path.exists(STATE_PATH):
        return json.load(open(STATE_PATH))
    return {
        "objects": {
            "Namespace/kube-system": {
                "apiVersion": "v1", "kind": "Namespace",
                "metadata": {"name": "kube-system", "labels": {"kubernetes.io/metadata.name": "kube-system"}},
            },
            "Namespace/default": {
                "apiVersion": "v1", "kind": "Namespace",
                "metadata": {"name": "default", "labels": {"kubernetes.io/metadata.name": "default"}},
            },
            "Node/kf-node-1": {
                "apiVersion": "v1", "kind": "Node",
                "metadata": {"name": "kf-node-1", "labels": {"kubernetes.io/os": "linux"}},
                "status": {"conditions": [{"type": "Ready", "status": "True"}]},
            },
            "ClusterRole/cluster-admin": {
                "apiVersion": "rbac.authorization.k8s.io/v1", "kind": "ClusterRole",
                "metadata": {"name": "cluster-admin"},
                "rules": [{"apiGroups": ["*"], "resources": ["*"], "verbs": ["*"]}],
            },
            "ClusterRoleBinding/kf-bootstrap-admin": {
                "apiVersion": "rbac.authorization.k8s.io/v1", "kind": "ClusterRoleBinding",
                "metadata": {"name": "kf-bootstrap-admin"},
                "subjects": [{"kind": "Group", "name": "system:masters"}],
                "roleRef": {"apiGroup": "rbac.authorization.k8s.io", "kind": "ClusterRole", "name": "cluster-admin"},
            },
            "Pod/kube-system/coredns-kf": {
                "apiVersion": "v1", "kind": "Pod",
                "metadata": {"name": "coredns-kf", "namespace": "kube-system"},
                "spec": {"containers": [{"name": "coredns", "image": "coredns:1.11"}]},
                "status": {"phase": "Running"},
            },
        }
    }

def save_state(st):
    json.dump(st, open(STATE_PATH, "w"), indent=2)

# Minimal strict YAML parser supporting maps, lists, inline lists/dicts, quoted strings, bools, ints, folded scalars (>)
def parse_scalar(s):
    s = s.strip()
    if s == "" or s == "null" or s == "~":
        return None
    if s == "{}":
        return {}
    if s == "[]":
        return []
    if s.startswith("[") and s.endswith("]"):
        inner = s[1:-1].strip()
        if not inner:
            return []
        parts = []
        buf = ""
        inq = None
        for ch in inner:
            if ch in ("'", '"') and inq is None:
                inq = ch
                buf += ch
            elif ch == inq:
                inq = None
                buf += ch
            elif ch == "," and inq is None:
                parts.append(parse_scalar(buf))
                buf = ""
            else:
                buf += ch
        parts.append(parse_scalar(buf))
        return parts
    if s.startswith("{") and s.endswith("}"):
        try:
            return json.loads(s)
        except Exception:
            inner = s[1:-1].strip()
            d = {}
            if inner:
                for kv in inner.split(","):
                    if ":" in kv:
                        k, v = kv.split(":", 1)
                        d[k.strip().strip("'\"")] = parse_scalar(v)
            return d
    if (s.startswith('"') and s.endswith('"')) or (s.startswith("'") and s.endswith("'")):
        return s[1:-1]
    if s == "true":
        return True
    if s == "false":
        return False
    if re.fullmatch(r"-?[0-9]+", s):
        return int(s)
    return s

def split_kv(line):
    inq = None
    for i, ch in enumerate(line):
        if ch in ("'", '"') and inq is None:
            inq = ch
        elif ch == inq:
            inq = None
        elif ch == ":" and inq is None:
            if i + 1 == len(line) or line[i+1] in (" ", "\t"):
                return line[:i].strip().strip("'\""), line[i+1:].strip()
    return line.strip(), None

def parse_yaml_doc(text):
    raw_lines = []
    for ln in text.splitlines():
        st = ln.strip()
        if not st or st.startswith("#"):
            continue
        indent = len(ln) - len(ln.lstrip(" "))
        raw_lines.append((indent, st))
    if not raw_lines:
        return None
    def parse_block(idx, min_indent):
        if idx >= len(raw_lines):
            return None, idx
        ind, content = raw_lines[idx]
        if content.startswith("- ") or content == "-":
            arr = []
            while idx < len(raw_lines):
                i2, c2 = raw_lines[idx]
                if i2 < ind or not (c2.startswith("- ") or c2 == "-"):
                    break
                if i2 > ind:
                    break
                rest = c2[1:].strip() if c2 == "-" else c2[2:].strip()
                idx += 1
                if not rest:
                    val, idx = parse_block(idx, i2 + 1)
                    arr.append(val)
                elif rest in (">", "|"):
                    buf = []
                    while idx < len(raw_lines) and raw_lines[idx][0] > i2:
                        buf.append(raw_lines[idx][1])
                        idx += 1
                    arr.append(" ".join(buf))
                else:
                    k, v = split_kv(rest)
                    if v is not None and not (rest.startswith('"') or rest.startswith("'") or rest.startswith("[") or rest.startswith("{")):
                        obj = {}
                        if v == "" or v in (">", "|"):
                            if v in (">", "|"):
                                buf = []
                                while idx < len(raw_lines) and raw_lines[idx][0] > i2 + 2:
                                    buf.append(raw_lines[idx][1])
                                    idx += 1
                                obj[k] = " ".join(buf)
                            else:
                                val, idx = parse_block(idx, i2 + 1)
                                obj[k] = val
                        else:
                            obj[k] = parse_scalar(v)
                        # parse remaining keys belonging to this list-item mapping
                        item_indent = i2 + 2
                        while idx < len(raw_lines):
                            i3, c3 = raw_lines[idx]
                            if i3 < item_indent or (i3 == i2 and (c3.startswith("- ") or c3 == "-")):
                                break
                            if i3 > item_indent:
                                break
                            k3, v3 = split_kv(c3)
                            idx += 1
                            if v3 == "":
                                val3, idx = parse_block(idx, i3 + 1)
                                obj[k3] = val3
                            else:
                                obj[k3] = parse_scalar(v3)
                        arr.append(obj)
                    else:
                        arr.append(parse_scalar(rest))
            return arr, idx
        else:
            obj = {}
            base = ind
            while idx < len(raw_lines):
                i2, c2 = raw_lines[idx]
                if i2 < base:
                    break
                if i2 > base:
                    idx += 1
                    continue
                if c2.startswith("- "):
                    break
                k, v = split_kv(c2)
                idx += 1
                if v is None:
                    obj[k] = None
                elif v in (">", "|"):
                    buf = []
                    while idx < len(raw_lines) and raw_lines[idx][0] > i2:
                        buf.append(raw_lines[idx][1])
                        idx += 1
                    obj[k] = " ".join(buf)
                elif v == "":
                    if idx < len(raw_lines) and raw_lines[idx][0] > i2:
                        val, idx = parse_block(idx, i2 + 1)
                        obj[k] = val
                    elif idx < len(raw_lines) and raw_lines[idx][0] == i2 and raw_lines[idx][1].startswith("- "):
                        val, idx = parse_block(idx, i2)
                        obj[k] = val
                    else:
                        obj[k] = {}
                else:
                    obj[k] = parse_scalar(v)
            return obj, idx
    val, _ = parse_block(0, 0)
    return val

def obj_key(obj, default_ns="default"):
    kind = canon_kind(obj.get("kind", ""))
    meta = obj.get("metadata") or {}
    name = meta.get("name", "")
    if kind in CLUSTER_SCOPED:
        return f"{kind}/{name}"
    ns = meta.get("namespace") or default_ns
    return f"{kind}/{ns}/{name}"

def normalize_obj(obj, default_ns="default"):
    kind = canon_kind(obj.get("kind", ""))
    obj["kind"] = kind
    meta = obj.setdefault("metadata", {})
    if kind not in CLUSTER_SCOPED and not meta.get("namespace"):
        meta["namespace"] = default_ns
    if kind == "Secret" and isinstance(obj.get("stringData"), dict):
        data = obj.setdefault("data", {})
        for k, v in obj["stringData"].items():
            data[k] = base64.b64encode(str(v).encode()).decode()
    if kind == "Namespace":
        lbls = meta.setdefault("labels", {})
        lbls.setdefault("kubernetes.io/metadata.name", meta.get("name", ""))
    if kind == "Pod":
        spec = obj.get("spec") or {}
        phase = "Running"
        ns_sel = spec.get("nodeSelector") or {}
        for k, v in ns_sel.items():
            if k == "kubernetes.io/os" and v == "linux":
                continue
            phase = "Pending"
        aff = (spec.get("affinity") or {}).get("nodeAffinity") or {}
        req = aff.get("requiredDuringSchedulingIgnoredDuringExecution") or {}
        for term in req.get("nodeSelectorTerms") or []:
            for expr in term.get("matchExpressions") or []:
                if expr.get("key") != "kubernetes.io/os":
                    phase = "Pending"
        for c in spec.get("containers") or []:
            cmd = c.get("command") or []
            if cmd and "nonexistent" in cmd[0]:
                phase = "CrashLoopBackOff"
            if "does-not-exist" in (c.get("image") or ""):
                phase = "Pending"
        obj["status"] = {"phase": phase}
    if kind == "Deployment":
        spec = obj.get("spec") or {}
        rep = int(spec.get("replicas", 1))
        obj["status"] = {"replicas": rep, "readyReplicas": rep, "availableReplicas": rep}
    if kind == "Service":
        spec = obj.get("spec") or {}
        if not spec.get("clusterIP") and spec.get("type", "ClusterIP") != "ExternalName":
            spec["clusterIP"] = "10.96.0.42"
    return obj

def parse_jsonpath_tokens(expr):
    expr = expr.strip()
    if expr.startswith("{") and expr.endswith("}"):
        expr = expr[1:-1]
    if expr.startswith("."):
        expr = expr[1:]
    tokens = []
    i = 0
    while i < len(expr):
        if expr[i] == ".":
            i += 1
            continue
        if expr[i] == "[":
            j = expr.index("]", i)
            tokens.append(("idx", expr[i+1:j]))
            i = j + 1
            continue
        buf = ""
        while i < len(expr) and expr[i] not in (".", "["):
            if expr[i] == "\\" and i + 1 < len(expr):
                buf += expr[i+1]
                i += 2
            else:
                buf += expr[i]
                i += 1
        if buf:
            tokens.append(("key", buf))
    return tokens

def eval_jsonpath(obj, expr):
    tokens = parse_jsonpath_tokens(expr)
    cur = [obj]
    for kind, val in tokens:
        nxt = []
        for item in cur:
            if item is None:
                continue
            if kind == "key":
                if isinstance(item, dict) and val in item:
                    nxt.append(item[val])
            elif kind == "idx":
                if val == "*":
                    if isinstance(item, list):
                        nxt.extend(item)
                    elif isinstance(item, dict):
                        nxt.extend(item.values())
                else:
                    try:
                        idx = int(val)
                        if isinstance(item, list) and idx < len(item):
                            nxt.append(item[idx])
                    except Exception:
                        pass
        cur = nxt
    out = []
    for item in cur:
        if isinstance(item, bool):
            out.append("true" if item else "false")
        elif isinstance(item, (dict, list)):
            out.append(json.dumps(item))
        elif item is not None:
            out.append(str(item))
    return " ".join(out)

def format_jsonpath_template(obj, tpl):
    tpl = tpl.replace('{"\\n"}', "\n").replace("\\n", "\n")
    def repl(m):
        return eval_jsonpath(obj, m.group(0))
    return re.sub(r"\{[^{}]+\}", repl, tpl)

def compute_endpoints(st, ns, name):
    svc = st["objects"].get(f"Service/{ns}/{name}")
    if not svc:
        return None
    sel = (svc.get("spec") or {}).get("selector") or {}
    if not sel:
        return {"apiVersion": "v1", "kind": "Endpoints", "metadata": {"name": name, "namespace": ns}, "subsets": []}
    addrs = []
    for k, o in st["objects"].items():
        if o.get("kind") == "Deployment" and (o.get("metadata") or {}).get("namespace") == ns:
            lbls = (((o.get("spec") or {}).get("template") or {}).get("metadata") or {}).get("labels") or {}
            if all(lbls.get(sk) == sv for sk, sv in sel.items()):
                rep = int((o.get("spec") or {}).get("replicas", 1))
                for i in range(max(rep, 0)):
                    addrs.append({"ip": f"10.42.0.{10+i}"})
        if o.get("kind") == "Pod" and (o.get("metadata") or {}).get("namespace") == ns:
            lbls = (o.get("metadata") or {}).get("labels") or {}
            if all(lbls.get(sk) == sv for sk, sv in sel.items()):
                addrs.append({"ip": "10.42.0.50"})
    subsets = [{"addresses": addrs}] if addrs else []
    return {"apiVersion": "v1", "kind": "Endpoints", "metadata": {"name": name, "namespace": ns}, "subsets": subsets}

def check_rbac(st, verb, resource, as_user, ns):
    if not as_user.startswith("system:serviceaccount:"):
        return False
    parts = as_user.split(":")
    sa_ns, sa_name = parts[2], parts[3]
    def rule_matches(rule):
        verbs = rule.get("verbs") or []
        if "*" not in verbs and verb not in verbs:
            return False
        res_list = rule.get("resources") or []
        base_res = resource.split(".")[0]
        if "*" not in res_list and resource not in res_list and base_res not in res_list:
            return False
        return True
    def subj_matches(subjects):
        for s in subjects or []:
            if s.get("kind") == "ServiceAccount" and s.get("name") == sa_name and s.get("namespace", sa_ns) == sa_ns:
                return True
        return False
    for k, o in st["objects"].items():
        if o.get("kind") == "ClusterRoleBinding" and subj_matches(o.get("subjects")):
            rref = o.get("roleRef") or {}
            cr = st["objects"].get(f"ClusterRole/{rref.get('name','')}")
            if cr and any(rule_matches(r) for r in cr.get("rules") or []):
                return True
        if o.get("kind") == "RoleBinding" and (o.get("metadata") or {}).get("namespace") == ns and subj_matches(o.get("subjects")):
            rref = o.get("roleRef") or {}
            rk = canon_kind(rref.get("kind", "Role"))
            role = st["objects"].get(f"ClusterRole/{rref.get('name','')}" if rk == "ClusterRole" else f"Role/{ns}/{rref.get('name','')}")
            if role and any(rule_matches(r) for r in role.get("rules") or []):
                return True
    return False

def deep_merge(dst, patch):
    for k, v in patch.items():
        if isinstance(v, dict) and isinstance(dst.get(k), dict):
            deep_merge(dst[k], v)
        else:
            dst[k] = v

def main():
    args = sys.argv[1:]
    ns = "default"
    output = ""
    dry_run = False
    all_ns = False
    ignore_nf = False
    as_user = ""
    file_arg = None
    patch_arg = None
    pos = []
    i = 0
    while i < len(args):
        a = args[i]
        if a in ("-n", "--namespace") and i + 1 < len(args):
            ns = args[i+1]; i += 2
        elif a.startswith("-n="):
            ns = a.split("=", 1)[1]; i += 1
        elif a in ("-o", "--output") and i + 1 < len(args):
            output = args[i+1]; i += 2
        elif a.startswith("-o="):
            output = a.split("=", 1)[1]; i += 1
        elif a == "--dry-run=client" or a == "--dry-run":
            dry_run = True; i += 1
        elif a in ("-A", "--all-namespaces"):
            all_ns = True; i += 1
        elif a.startswith("--ignore-not-found"):
            ignore_nf = True; i += 1
        elif a.startswith("--as="):
            as_user = a.split("=", 1)[1]; i += 1
        elif a == "--as" and i + 1 < len(args):
            as_user = args[i+1]; i += 2
        elif a in ("-f", "--filename") and i + 1 < len(args):
            file_arg = args[i+1]; i += 2
        elif a in ("-p", "--patch") and i + 1 < len(args):
            patch_arg = args[i+1]; i += 2
        elif a.startswith("-p="):
            patch_arg = a.split("=", 1)[1]; i += 1
        elif a in ("--type", "--force", "--show-labels", "--overwrite", "--record", "--grace-period"):
            if a in ("--type", "--grace-period") and i + 1 < len(args):
                i += 2
            else:
                i += 1
        elif a.startswith("--type=") or a.startswith("--grace-period=") or a.startswith("--replicas="):
            if a.startswith("--replicas="):
                pos.append(a)
            i += 1
        elif a.startswith("--"):
            i += 1
        else:
            pos.append(a); i += 1

    if not pos:
        sys.exit(1)
    cmd = pos[0]
    st = load_state()

    if cmd in ("apply", "replace"):
        raw = sys.stdin.read() if file_arg == "-" else open(file_arg).read()
        for chunk in re.split(r"(?m)^---\s*$", raw):
            doc = parse_yaml_doc(chunk)
            if not doc or not isinstance(doc, dict) or not doc.get("kind"):
                continue
            doc = normalize_obj(doc, ns)
            st["objects"][obj_key(doc, ns)] = doc
            print(f"{doc['kind'].lower()}/{doc['metadata']['name']} configured")
        save_state(st)
        return

    if cmd == "create":
        kind = canon_kind(pos[1])
        name = pos[2] if len(pos) > 2 else ""
        obj = {"apiVersion": "v1", "kind": kind, "metadata": {"name": name}}
        if kind not in CLUSTER_SCOPED:
            obj["metadata"]["namespace"] = ns
        obj = normalize_obj(obj, ns)
        if dry_run:
            if "yaml" in output:
                print(f"apiVersion: {obj['apiVersion']}\nkind: {obj['kind']}\nmetadata:\n  name: {name}" + (f"\n  namespace: {ns}" if kind not in CLUSTER_SCOPED else ""))
            else:
                print(json.dumps(obj))
            return
        st["objects"][obj_key(obj, ns)] = obj
        save_state(st)
        print(f"{kind.lower()}/{name} created")
        return

    if cmd == "delete":
        if file_arg:
            return
        tgt = pos[1]
        if "/" in tgt:
            k, nm = tgt.split("/", 1)
        else:
            k, nm = tgt, pos[2]
        ck = canon_kind(k)
        key = f"{ck}/{nm}" if ck in CLUSTER_SCOPED else f"{ck}/{ns}/{nm}"
        if key in st["objects"]:
            del st["objects"][key]
            save_state(st)
            print(f"{ck.lower()} \"{nm}\" deleted")
        elif ignore_nf:
            return
        else:
            sys.stderr.write(f"Error from server (NotFound): {ck} \"{nm}\" not found\n")
            sys.exit(1)
        return

    if cmd == "scale":
        tgt = pos[1]
        rep = 1
        for p in pos[2:]:
            if p.startswith("--replicas="):
                rep = int(p.split("=", 1)[1])
        k, nm = tgt.split("/", 1)
        ck = canon_kind(k)
        key = f"{ck}/{ns}/{nm}"
        o = st["objects"].get(key)
        if not o:
            sys.exit(1)
        o.setdefault("spec", {})["replicas"] = rep
        o["status"] = {"replicas": rep, "readyReplicas": rep, "availableReplicas": rep}
        save_state(st)
        print(f"{ck.lower()}.{nm} scaled")
        return

    if cmd == "rollout":
        sub = pos[1]
        if sub == "undo":
            k, nm = pos[2].split("/", 1)
            o = st["objects"].get(f"{canon_kind(k)}/{ns}/{nm}")
            if not o or "_previousContainers" not in o:
                sys.exit(1)
            o["spec"]["template"]["spec"]["containers"] = o.pop("_previousContainers")
            save_state(st)
        return

    if cmd == "exec":
        # Model default-deny ingress: traffic passes only once an allow rule exists.
        pols = [o for o in st["objects"].values() if o.get("kind") == "NetworkPolicy" and o.get("metadata", {}).get("namespace") == ns]
        if pols and not any(p.get("spec", {}).get("ingress") for p in pols):
            sys.exit(1)
        return

    if cmd == "set":
        sub = pos[1]
        tgt = pos[2]
        k, nm = tgt.split("/", 1)
        ck = canon_kind(k)
        key = f"{ck}/{ns}/{nm}"
        o = st["objects"].get(key)
        if not o:
            sys.exit(1)
        if sub == "image":
            cname, img = pos[3].split("=", 1)
            containers = o["spec"]["template"]["spec"]["containers"] if ck == "Deployment" else o["spec"]["containers"]
            o["_previousContainers"] = json.loads(json.dumps(containers))
            for c in containers:
                if c.get("name") == cname:
                    c["image"] = img
            o = normalize_obj(o, ns)
            save_state(st)
            print(f"{ck.lower()}/{nm} image updated")
        return

    if cmd == "label":
        tgt = pos[1]
        if "/" in tgt:
            k, nm = tgt.split("/", 1); kv_args = pos[2:]
        else:
            k, nm = tgt, pos[2]; kv_args = pos[3:]
        ck = canon_kind(k)
        key = f"{ck}/{nm}" if ck in CLUSTER_SCOPED else f"{ck}/{ns}/{nm}"
        o = st["objects"].get(key)
        if not o:
            sys.exit(1)
        lbls = o.setdefault("metadata", {}).setdefault("labels", {})
        for kv in kv_args:
            if "=" in kv:
                lk, lv = kv.split("=", 1)
                lbls[lk] = lv
        save_state(st)
        return

    if cmd == "annotate":
        tgt = pos[1]
        if "/" in tgt:
            k, nm = tgt.split("/", 1); kv_args = pos[2:]
        else:
            k, nm = tgt, pos[2]; kv_args = pos[3:]
        ck = canon_kind(k)
        key = f"{ck}/{nm}" if ck in CLUSTER_SCOPED else f"{ck}/{ns}/{nm}"
        o = st["objects"].get(key)
        if not o:
            sys.exit(1)
        anns = o.setdefault("metadata", {}).setdefault("annotations", {})
        for kv in kv_args:
            if "=" in kv:
                ak, av = kv.split("=", 1)
                anns[ak] = av
        save_state(st)
        return

    if cmd == "patch":
        tgt = pos[1]
        if "/" in tgt:
            k, nm = tgt.split("/", 1)
        else:
            k, nm = tgt, pos[2]
        ck = canon_kind(k)
        key = f"{ck}/{nm}" if ck in CLUSTER_SCOPED else f"{ck}/{ns}/{nm}"
        o = st["objects"].get(key)
        if not o:
            sys.exit(1)
        deep_merge(o, json.loads(patch_arg))
        save_state(st)
        return

    if cmd == "auth" and len(pos) >= 4 and pos[1] == "can-i":
        verb, res = pos[2], pos[3]
        allowed = check_rbac(st, verb, res, as_user, ns)
        print("yes" if allowed else "no")
        sys.exit(0 if allowed else 1)

    if cmd == "api-resources":
        print("NAME         SHORTNAMES   APIVERSION   NAMESPACED   KIND")
        print("configmaps   cm           v1           true         ConfigMap")
        print("pods         po           v1           true         Pod")
        print("secrets                   v1           true         Secret")
        return

    if cmd == "describe":
        tgt = pos[1]
        print(f"Name: {tgt}\nNamespace: {ns}")
        return

    if cmd == "get":
        tgt = pos[1]
        if tgt == "endpoints" and len(pos) >= 3:
            ep = compute_endpoints(st, ns, pos[2])
            if not ep:
                sys.stderr.write("not found\n"); sys.exit(1)
            if output == "json":
                print(json.dumps(ep))
            else:
                print(f"NAME        ENDPOINTS\n{pos[2]}  10.42.0.10:80")
            return
        if "/" in tgt:
            k, nm = tgt.split("/", 1)
            ck = canon_kind(k)
            key = f"{ck}/{nm}" if ck in CLUSTER_SCOPED else f"{ck}/{ns}/{nm}"
            o = st["objects"].get(key)
            if not o:
                sys.stderr.write(f"Error from server (NotFound): {ck} \"{nm}\" not found\n")
                sys.exit(1)
            if output == "json":
                print(json.dumps(o))
            elif output.startswith("jsonpath="):
                print(format_jsonpath_template(o, output[len("jsonpath="):]), end="")
            elif output == "name":
                print(f"{ck.lower()}/{nm}")
            else:
                print(json.dumps(o, indent=2))
            return
        ck = canon_kind(tgt)
        if len(pos) >= 3:
            nm = pos[2]
            key = f"{ck}/{nm}" if ck in CLUSTER_SCOPED else f"{ck}/{ns}/{nm}"
            o = st["objects"].get(key)
            if not o:
                sys.stderr.write(f"Error from server (NotFound): {ck} \"{nm}\" not found\n")
                sys.exit(1)
            if output == "json":
                print(json.dumps(o))
            elif output.startswith("jsonpath="):
                print(format_jsonpath_template(o, output[len("jsonpath="):]), end="")
            else:
                print(json.dumps(o, indent=2))
            return
        # List query
        items = [o for o in st["objects"].values() if o.get("kind") == ck and (ck in CLUSTER_SCOPED or all_ns or (o.get("metadata") or {}).get("namespace") == ns)]
        if output == "json":
            print(json.dumps({"items": items}))
        elif ck == "Pod":
            print("NAMESPACE   NAME   READY   STATUS   RESTARTS   AGE")
            for o in items:
                print(f"{o['metadata'].get('namespace','default')}   {o['metadata']['name']}   1/1   Running   0   1m")
        elif ck == "Node":
            print("NAME        STATUS   ROLES           AGE   VERSION")
            for o in items:
                print(f"{o['metadata']['name']}   Ready    control-plane   1d    v1.32.0")
        elif ck == "ClusterRoleBinding":
            print("NAME   ROLE")
            for o in items:
                print(f"{o['metadata']['name']}   ClusterRole/{(o.get('roleRef') or {}).get('name','')}")
        elif ck == "Namespace":
            print("NAME   STATUS   AGE   LABELS")
            for o in items:
                print(f"{o['metadata']['name']}   Active   1d   {o['metadata'].get('labels',{})}")
        else:
            print("NAME")
            for o in items:
                print(o["metadata"]["name"])
        return

    sys.stderr.write(f"fake kubectl: unsupported command: {args}\n")
    sys.exit(1)

if __name__ == "__main__":
    main()
`

var bashFenceRe = regexp.MustCompile("(?s)```bash\\s*\\n(.*?)\\n```")

func extractBashBlocks(md string) string {
	matches := bashFenceRe.FindAllStringSubmatch(md, -1)
	var parts []string
	for _, m := range matches {
		parts = append(parts, m[1])
	}
	return strings.Join(parts, "\n")
}

func remapPaths(s, courseDir, backupDir string) string {
	s = strings.ReplaceAll(s, "/opt/course", courseDir)
	s = strings.ReplaceAll(s, "/opt/backup", backupDir)
	return s
}

func runShell(t *testing.T, script, binDir, statePath string) (string, string, int) {
	t.Helper()
	cmd := exec.Command("bash", "-euo", "pipefail", "-c", script)
	cmd.Env = append(os.Environ(),
		"PATH="+binDir+":"+os.Getenv("PATH"),
		"FAKE_K8S_STATE="+statePath,
		"KUBECONFIG=/dev/null",
	)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			code = -1
		}
	}
	return stdout.String(), stderr.String(), code
}

func TestAllHandsOnLabsThreePhase(t *testing.T) {
	binDir := filepath.Join(t.TempDir(), "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(binDir, "kubectl"), []byte(fakeKubectlPy), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(binDir, "trivy"), []byte("#!/usr/bin/env bash\necho 'Version: 0.58.0'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(binDir, "etcdutl"), []byte("#!/usr/bin/env bash\necho 'etcdutl stub ok'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+":"+os.Getenv("PATH"))

	banks := []string{"cka-lite", "ckad-lite", "cks-lab"}
	totalLabs := 0
	for _, bid := range banks {
		b, err := bank.LoadBank(filepath.Join("..", "..", "banks", bid))
		if err != nil {
			t.Fatalf("load bank %s: %v", bid, err)
		}
		for _, q := range b.Questions {
			totalLabs++
			q := q
			b := b
			t.Run(fmt.Sprintf("%s/%s", bid, q.ID), func(t *testing.T) {
				// Verify alternate seed renders cleanly with zero unresolved templates
				altParams := bank.ResolveParams("f00d42", q)
				altQ, err := b.ReadQuestionMarkdown(q.ID, altParams)
				if err != nil {
					t.Fatalf("read question.md: %v", err)
				}
				if strings.Contains(altQ, "{{") {
					t.Fatalf("unresolved template in question.md for seed f00d42")
				}
				altSol, err := b.ReadSolution(q.ID, altParams)
				if err != nil {
					t.Fatalf("read solution.md: %v", err)
				}
				if strings.Contains(altSol, "{{") {
					t.Fatalf("unresolved template in solution.md for seed f00d42")
				}

				tmp := t.TempDir()
				courseDir := filepath.Join(tmp, "course")
				backupDir := filepath.Join(tmp, "backup")
				statePath := filepath.Join(tmp, "state.json")
				_ = os.MkdirAll(courseDir, 0o755)
				_ = os.MkdirAll(backupDir, 0o755)

				params := bank.ResolveParams("a1b2c3", q)
				rawSetup, err := os.ReadFile(b.RuntimePath(q.ID, "setup.sh"))
				if err != nil {
					t.Fatalf("read setup.sh: %v", err)
				}
				renderedSetup, err := bank.RenderText(string(rawSetup), params)
				if err != nil {
					t.Fatalf("render setup.sh: %v", err)
				}
				setupScript := remapPaths(renderedSetup, courseDir, backupDir)

				renderedSol, err := b.ReadSolution(q.ID, params)
				if err != nil {
					t.Fatalf("render solution.md: %v", err)
				}
				solScript := remapPaths(extractBashBlocks(renderedSol), courseDir, backupDir)
				if strings.TrimSpace(solScript) == "" {
					t.Fatalf("solution.md has no bash code block")
				}

				checks, err := b.ReadChecks(q.ID, params)
				if err != nil {
					t.Fatalf("read checks.json: %v", err)
				}
				remappedBank := *b
				tmpBankDir := filepath.Join(tmp, "bank")
				remappedBank.Dir = tmpBankDir
				for i := range checks {
					checks[i].Path = remapPaths(checks[i].Path, courseDir, backupDir)
					checks[i].Contains = remapPaths(checks[i].Contains, courseDir, backupDir)
					if checks[i].Kind == "script" && checks[i].Script != "" {
						rawScr, err := os.ReadFile(b.PrivatePath(q.ID, checks[i].Script))
						if err != nil {
							t.Fatalf("read script check %s: %v", checks[i].Script, err)
						}
						renderedScr, err := bank.RenderText(string(rawScr), params)
						if err != nil {
							t.Fatalf("render script check %s: %v", checks[i].Script, err)
						}
						dst := remappedBank.PrivatePath(q.ID, checks[i].Script)
						_ = os.MkdirAll(filepath.Dir(dst), 0o755)
						_ = os.WriteFile(dst, []byte(remapPaths(renderedScr, courseDir, backupDir)), 0o755)
					}
				}

				runner := grader.LocalRunner{
					Kubeconfig: "/dev/null",
					Env: []string{
						"PATH=" + binDir + ":" + os.Getenv("PATH"),
						"FAKE_K8S_STATE=" + statePath,
					},
				}

				runAllChecks := func() (int, int, []grader.CheckResult) {
					earned, total := 0, 0
					var res []grader.CheckResult
					for _, c := range checks {
						cr := grader.RunCheck(context.Background(), &remappedBank, q.ID, c, runner)
						earned += cr.Earned
						total += cr.Points
						res = append(res, cr)
					}
					return earned, total, res
				}

				// Run setup.sh
				if out, errOut, code := runShell(t, setupScript, binDir, statePath); code != 0 {
					t.Fatalf("setup.sh failed (exit %d):\nstdout: %s\nstderr: %s", code, out, errOut)
				}

				// Phase 1: pre-check right after setup.sh MUST NOT pass
				preEarned, preTotal, preChecks := runAllChecks()
				if preTotal == 0 || preEarned >= preTotal {
					t.Fatalf("PHASE 1 FAILED (free pass! %d/%d): checks=%+v", preEarned, preTotal, preChecks)
				}

				// Phase 2: solution bash block(s) MUST exit 0 with no command not found / sed errors
				out, errOut, code := runShell(t, solScript, binDir, statePath)
				if code != 0 {
					t.Fatalf("PHASE 2 FAILED (solution exit %d):\nscript:\n%s\nstdout: %s\nstderr: %s", code, solScript, out, errOut)
				}
				if strings.Contains(errOut, "command not found") || strings.Contains(errOut, "sed:") {
					t.Fatalf("PHASE 2 FAILED (clean stderr check):\nstderr: %s", errOut)
				}

				// Phase 3: post-check MUST pass 100%
				postEarned, postTotal, postChecks := runAllChecks()
				if postEarned != postTotal {
					t.Fatalf("PHASE 3 FAILED (post-check %d/%d): checks=%+v", postEarned, postTotal, postChecks)
				}
			})
		}
	}
	t.Logf("3-PHASE VERIFIED %d hands-on labs across cka-lite, ckad-lite, cks-lab!", totalLabs)
}
