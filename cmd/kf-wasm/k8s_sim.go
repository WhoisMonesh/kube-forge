package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type memCluster struct {
	Objects map[string]map[string]any
	Files   map[string]string
	Cwd     string
	Env     map[string]string
}

var kindMap = map[string]string{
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
	"hpa": "HorizontalPodAutoscaler", "horizontalpodautoscaler": "HorizontalPodAutoscaler", "horizontalpodautoscalers": "HorizontalPodAutoscaler",
	"rq": "ResourceQuota", "resourcequota": "ResourceQuota", "resourcequotas": "ResourceQuota",
	"lr": "LimitRange", "limitrange": "LimitRange", "limitranges": "LimitRange",
	"pc": "PriorityClass", "priorityclass": "PriorityClass", "priorityclasses": "PriorityClass",
	"pdb": "PodDisruptionBudget", "poddisruptionbudget": "PodDisruptionBudget", "poddisruptionbudgets": "PodDisruptionBudget",
	"crd": "CustomResourceDefinition", "customresourcedefinition": "CustomResourceDefinition", "customresourcedefinitions": "CustomResourceDefinition",
	"cj": "CronJob", "cronjob": "CronJob", "cronjobs": "CronJob",
	"job": "Job", "jobs": "Job",
	"httproute": "HTTPRoute", "httproutes": "HTTPRoute",
}

var clusterScoped = map[string]bool{
	"Namespace": true, "Node": true, "PersistentVolume": true, "StorageClass": true,
	"ClusterRole": true, "ClusterRoleBinding": true, "PriorityClass": true, "CustomResourceDefinition": true,
}

func canonKind(k string) string {
	kl := strings.ToLower(strings.TrimSpace(k))
	if v, ok := kindMap[kl]; ok {
		return v
	}
	return k
}

func newMemCluster() *memCluster {
	c := &memCluster{
		Objects: map[string]map[string]any{},
		Files:   map[string]string{},
		Cwd:     "/opt/course",
		Env:     map[string]string{"HOME": "/root", "PATH": "/usr/local/bin:/usr/bin:/bin"},
	}
	c.seedDefaults()
	return c
}

func (c *memCluster) seedDefaults() {
	c.Objects["Namespace/kube-system"] = map[string]any{
		"apiVersion": "v1", "kind": "Namespace",
		"metadata": map[string]any{"name": "kube-system", "labels": map[string]any{"kubernetes.io/metadata.name": "kube-system"}},
	}
	c.Objects["Namespace/default"] = map[string]any{
		"apiVersion": "v1", "kind": "Namespace",
		"metadata": map[string]any{"name": "default", "labels": map[string]any{"kubernetes.io/metadata.name": "default"}},
	}
	c.Objects["Node/kf-wasm-node"] = map[string]any{
		"apiVersion": "v1", "kind": "Node",
		"metadata": map[string]any{"name": "kf-wasm-node", "labels": map[string]any{"kubernetes.io/os": "linux"}},
		"status": map[string]any{
			"conditions": []any{map[string]any{"type": "Ready", "status": "True"}},
			"nodeInfo":   map[string]any{"kubeletVersion": "v1.32.2-wasm", "architecture": "wasm32"},
			"capacity":   map[string]any{"cpu": "2", "memory": "2Gi"},
		},
	}
	c.Objects["ClusterRole/cluster-admin"] = map[string]any{
		"apiVersion": "rbac.authorization.k8s.io/v1", "kind": "ClusterRole",
		"metadata": map[string]any{"name": "cluster-admin"},
		"rules":    []any{map[string]any{"apiGroups": []any{"*"}, "resources": []any{"*"}, "verbs": []any{"*"}}},
	}
	c.Objects["ClusterRoleBinding/kf-bootstrap-admin"] = map[string]any{
		"apiVersion": "rbac.authorization.k8s.io/v1", "kind": "ClusterRoleBinding",
		"metadata": map[string]any{"name": "kf-bootstrap-admin"},
		"subjects": []any{map[string]any{"kind": "Group", "name": "system:masters"}},
		"roleRef":  map[string]any{"apiGroup": "rbac.authorization.k8s.io", "kind": "ClusterRole", "name": "cluster-admin"},
	}
	c.Objects["Pod/kube-system/coredns-wasm"] = map[string]any{
		"apiVersion": "v1", "kind": "Pod",
		"metadata": map[string]any{"name": "coredns-wasm", "namespace": "kube-system"},
		"spec":     map[string]any{"containers": []any{map[string]any{"name": "coredns", "image": "coredns:1.11"}}},
		"status":   map[string]any{"phase": "Running"},
	}
}

func (c *memCluster) reset() {
	c.Objects = map[string]map[string]any{}
	c.Files = map[string]string{}
	c.Cwd = "/opt/course"
	c.seedDefaults()
}

func (c *memCluster) resolvePath(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return c.Cwd
	}
	if strings.HasPrefix(p, "/") {
		return path.Clean(p)
	}
	return path.Clean(path.Join(c.Cwd, p))
}

func asMap(v any) map[string]any {
	if m, ok := v.(map[string]any); ok {
		return m
	}
	return nil
}

func asSlice(v any) []any {
	if s, ok := v.([]any); ok {
		return s
	}
	return nil
}

func asString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case bool:
		if t {
			return "true"
		}
		return "false"
	case int:
		return strconv.Itoa(t)
	case int64:
		return strconv.FormatInt(t, 10)
	case float64:
		if t == float64(int64(t)) {
			return strconv.FormatInt(int64(t), 10)
		}
		return strconv.FormatFloat(t, 'f', -1, 64)
	case nil:
		return ""
	default:
		b, _ := json.Marshal(t)
		return string(b)
	}
}

func asInt(v any, def int) int {
	switch t := v.(type) {
	case int:
		return t
	case int64:
		return int(t)
	case float64:
		return int(t)
	case string:
		if n, err := strconv.Atoi(t); err == nil {
			return n
		}
	}
	return def
}

func objKey(obj map[string]any, defaultNS string) string {
	kind := canonKind(asString(obj["kind"]))
	meta := asMap(obj["metadata"])
	name := asString(meta["name"])
	if clusterScoped[kind] {
		return kind + "/" + name
	}
	ns := asString(meta["namespace"])
	if ns == "" {
		ns = defaultNS
	}
	return kind + "/" + ns + "/" + name
}

func normalizeObj(obj map[string]any, defaultNS string) map[string]any {
	kind := canonKind(asString(obj["kind"]))
	obj["kind"] = kind
	meta := asMap(obj["metadata"])
	if meta == nil {
		meta = map[string]any{}
		obj["metadata"] = meta
	}
	if !clusterScoped[kind] && asString(meta["namespace"]) == "" {
		meta["namespace"] = defaultNS
	}
	if kind == "Secret" {
		if sd := asMap(obj["stringData"]); sd != nil {
			data := asMap(obj["data"])
			if data == nil {
				data = map[string]any{}
				obj["data"] = data
			}
			for k, v := range sd {
				data[k] = base64.StdEncoding.EncodeToString([]byte(asString(v)))
			}
			delete(obj, "stringData")
		}
	}
	if kind == "Job" {
		spec := asMap(obj["spec"])
		done := asInt(spec["completions"], 1)
		st := map[string]any{"succeeded": done, "conditions": []any{map[string]any{"type": "Complete", "status": "True"}}}
		if asString(spec["completionMode"]) == "Indexed" {
			if done > 1 {
				st["completedIndexes"] = fmt.Sprintf("0-%d", done-1)
			} else {
				st["completedIndexes"] = "0"
			}
		}
		obj["status"] = st
	}
	if kind == "Namespace" {
		lbls := asMap(meta["labels"])
		if lbls == nil {
			lbls = map[string]any{}
			meta["labels"] = lbls
		}
		if asString(lbls["kubernetes.io/metadata.name"]) == "" {
			lbls["kubernetes.io/metadata.name"] = asString(meta["name"])
		}
	}
	if kind == "Pod" {
		spec := asMap(obj["spec"])
		phase := "Running"
		for k, v := range asMap(spec["nodeSelector"]) {
			if k == "kubernetes.io/os" && asString(v) == "linux" {
				continue
			}
			phase = "Pending"
		}
		if aff := asMap(spec["affinity"]); aff != nil {
			if na := asMap(aff["nodeAffinity"]); na != nil {
				if req := asMap(na["requiredDuringSchedulingIgnoredDuringExecution"]); req != nil {
					for _, t := range asSlice(req["nodeSelectorTerms"]) {
						tm := asMap(t)
						for _, ex := range asSlice(tm["matchExpressions"]) {
							em := asMap(ex)
							if asString(em["key"]) != "kubernetes.io/os" {
								phase = "Pending"
							}
						}
					}
				}
			}
		}
		for _, ct := range asSlice(spec["containers"]) {
			cm := asMap(ct)
			if cmd := asSlice(cm["command"]); len(cmd) > 0 && strings.Contains(asString(cmd[0]), "nonexistent") {
				phase = "CrashLoopBackOff"
			}
			if strings.Contains(asString(cm["image"]), "does-not-exist") {
				phase = "ImagePullBackOff"
			}
			for _, pn := range []string{"readinessProbe", "livenessProbe"} {
				if hg := asMap(asMap(cm[pn])["httpGet"]); hg != nil {
					p := asString(hg["path"])
					if strings.Contains(p, "/wrong") || strings.Contains(p, "/dead") || strings.Contains(p, "/broken") {
						phase = "CrashLoopBackOff"
					}
				}
			}
		}
		obj["status"] = map[string]any{"phase": phase}
	}
	if kind == "Deployment" {
		spec := asMap(obj["spec"])
		rep := 1
		if _, has := spec["replicas"]; has {
			rep = asInt(spec["replicas"], 1)
		}
		rr := rep
		tmplSpec := asMap(asMap(spec["template"])["spec"])
		for _, ct := range asSlice(tmplSpec["containers"]) {
			cm := asMap(ct)
			if strings.Contains(asString(cm["image"]), "does-not-exist") {
				rr = 0
			}
			if cmd := asSlice(cm["command"]); len(cmd) > 0 && strings.Contains(asString(cmd[0]), "nonexistent") {
				rr = 0
			}
		}
		obj["status"] = map[string]any{"replicas": rep, "readyReplicas": rr, "availableReplicas": rr}
	}
	if kind == "Service" {
		spec := asMap(obj["spec"])
		if spec != nil && asString(spec["clusterIP"]) == "" && asString(spec["type"]) != "ExternalName" {
			spec["clusterIP"] = "10.96.0.42"
		}
	}
	return obj
}

// --- Minimal strict YAML parser matching kube-forge manifests ---

type yamlLine struct {
	indent  int
	content string
}

func parseScalar(s string) any {
	s = strings.TrimSpace(s)
	if s == "" || s == "null" || s == "~" {
		return nil
	}
	if s == "{}" {
		return map[string]any{}
	}
	if s == "[]" {
		return []any{}
	}
	if strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]") {
		inner := strings.TrimSpace(s[1 : len(s)-1])
		if inner == "" {
			return []any{}
		}
		var parts []any
		var buf strings.Builder
		var inq rune
		for _, ch := range inner {
			if (ch == '\'' || ch == '"') && inq == 0 {
				inq = ch
				buf.WriteRune(ch)
			} else if ch == inq {
				inq = 0
				buf.WriteRune(ch)
			} else if ch == ',' && inq == 0 {
				parts = append(parts, parseScalar(buf.String()))
				buf.Reset()
			} else {
				buf.WriteRune(ch)
			}
		}
		parts = append(parts, parseScalar(buf.String()))
		return parts
	}
	if strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}") {
		var m map[string]any
		if json.Unmarshal([]byte(s), &m) == nil {
			return m
		}
		out := map[string]any{}
		inner := strings.TrimSpace(s[1 : len(s)-1])
		if inner != "" {
			for _, kv := range strings.Split(inner, ",") {
				if idx := strings.IndexByte(kv, ':'); idx >= 0 {
					k := strings.Trim(strings.TrimSpace(kv[:idx]), `"'`)
					out[k] = parseScalar(kv[idx+1:])
				}
			}
		}
		return out
	}
	if len(s) >= 2 && ((s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'')) {
		return s[1 : len(s)-1]
	}
	if s == "true" {
		return true
	}
	if s == "false" {
		return false
	}
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	return s
}

func splitYAMLKV(s string) (string, string, bool) {
	var inq rune
	for i, ch := range s {
		if (ch == '\'' || ch == '"') && inq == 0 {
			inq = ch
		} else if ch == inq {
			inq = 0
		} else if ch == ':' && inq == 0 {
			if i+1 == len(s) || s[i+1] == ' ' || s[i+1] == '\t' {
				k := strings.Trim(strings.TrimSpace(s[:i]), `"'`)
				v := strings.TrimSpace(s[i+1:])
				return k, v, true
			}
		}
	}
	return strings.TrimSpace(s), "", false
}

func parseYAMLDoc(text string) map[string]any {
	var lines []yamlLine
	for _, ln := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		st := strings.TrimSpace(ln)
		if st == "" || strings.HasPrefix(st, "#") {
			continue
		}
		ind := len(ln) - len(strings.TrimLeft(ln, " "))
		lines = append(lines, yamlLine{indent: ind, content: st})
	}
	if len(lines) == 0 {
		return nil
	}
	var parseBlock func(idx int) (any, int)
	parseBlock = func(idx int) (any, int) {
		if idx >= len(lines) {
			return nil, idx
		}
		base := lines[idx].indent
		c0 := lines[idx].content
		if strings.HasPrefix(c0, "- ") || c0 == "-" {
			var arr []any
			for idx < len(lines) {
				ln := lines[idx]
				if ln.indent < base || !(strings.HasPrefix(ln.content, "- ") || ln.content == "-") {
					break
				}
				if ln.indent > base {
					break
				}
				rest := ""
				if ln.content != "-" {
					rest = strings.TrimSpace(ln.content[2:])
				}
				idx++
				if rest == "" {
					val, next := parseBlock(idx)
					arr = append(arr, val)
					idx = next
					continue
				}
				if rest == ">" || rest == "|" {
					var buf []string
					for idx < len(lines) && lines[idx].indent > ln.indent {
						buf = append(buf, lines[idx].content)
						idx++
					}
					arr = append(arr, strings.Join(buf, " "))
					continue
				}
				if k, v, ok := splitYAMLKV(rest); ok && !strings.HasPrefix(rest, `"`) && !strings.HasPrefix(rest, `'`) && !strings.HasPrefix(rest, `[`) && !strings.HasPrefix(rest, `{`) {
					obj := map[string]any{}
					if v == ">" || v == "|" {
						var buf []string
						for idx < len(lines) && lines[idx].indent > ln.indent+2 {
							buf = append(buf, lines[idx].content)
							idx++
						}
						obj[k] = strings.Join(buf, " ")
					} else if v == "" {
						if idx < len(lines) && lines[idx].indent > ln.indent+2 {
							val, next := parseBlock(idx)
							obj[k] = val
							idx = next
						} else {
							obj[k] = map[string]any{}
						}
					} else {
						obj[k] = parseScalar(v)
					}
					itemInd := ln.indent + 2
					for idx < len(lines) {
						l3 := lines[idx]
						if l3.indent < itemInd || (l3.indent == ln.indent && (strings.HasPrefix(l3.content, "- ") || l3.content == "-")) {
							break
						}
						if l3.indent > itemInd {
							break
						}
						k3, v3, ok3 := splitYAMLKV(l3.content)
						if !ok3 {
							idx++
							continue
						}
						idx++
						if v3 == "" {
							val3, next3 := parseBlock(idx)
							obj[k3] = val3
							idx = next3
						} else if v3 == ">" || v3 == "|" {
							var buf []string
							for idx < len(lines) && lines[idx].indent > l3.indent {
								buf = append(buf, lines[idx].content)
								idx++
							}
							obj[k3] = strings.Join(buf, " ")
						} else {
							obj[k3] = parseScalar(v3)
						}
					}
					arr = append(arr, obj)
					continue
				}
				arr = append(arr, parseScalar(rest))
			}
			return arr, idx
		}

		obj := map[string]any{}
		for idx < len(lines) {
			ln := lines[idx]
			if ln.indent < base {
				break
			}
			if ln.indent > base {
				idx++
				continue
			}
			if strings.HasPrefix(ln.content, "- ") {
				break
			}
			k, v, ok := splitYAMLKV(ln.content)
			if !ok {
				idx++
				continue
			}
			idx++
			if v == ">" || v == "|" {
				var buf []string
				for idx < len(lines) && lines[idx].indent > ln.indent {
					buf = append(buf, lines[idx].content)
					idx++
				}
				obj[k] = strings.Join(buf, " ")
			} else if v == "" {
				if idx < len(lines) && (lines[idx].indent > ln.indent || (lines[idx].indent == ln.indent && strings.HasPrefix(lines[idx].content, "- "))) {
					val, next := parseBlock(idx)
					obj[k] = val
					idx = next
				} else {
					obj[k] = map[string]any{}
				}
			} else {
				obj[k] = parseScalar(v)
			}
		}
		return obj, idx
	}
	v, _ := parseBlock(0)
	return asMap(v)
}

var docSplitRe = regexp.MustCompile(`(?m)^---\s*$`)

func parseMultiYAML(raw string) []map[string]any {
	var out []map[string]any
	for _, chunk := range docSplitRe.Split(raw, -1) {
		doc := parseYAMLDoc(chunk)
		if doc != nil && asString(doc["kind"]) != "" {
			out = append(out, doc)
		}
	}
	return out
}

// --- JSONPath evaluator ---

type jpTok struct {
	kind string // key | idx
	val  string
}

func parseJPTokens(expr string) []jpTok {
	expr = strings.TrimSpace(expr)
	if strings.HasPrefix(expr, "{") && strings.HasSuffix(expr, "}") {
		expr = expr[1 : len(expr)-1]
	}
	expr = strings.TrimPrefix(expr, ".")
	var toks []jpTok
	for i := 0; i < len(expr); {
		if expr[i] == '.' {
			i++
			continue
		}
		if expr[i] == '[' {
			j := strings.IndexByte(expr[i:], ']')
			if j < 0 {
				break
			}
			toks = append(toks, jpTok{kind: "idx", val: expr[i+1 : i+j]})
			i += j + 1
			continue
		}
		var buf strings.Builder
		for i < len(expr) && expr[i] != '.' && expr[i] != '[' {
			if expr[i] == '\\' && i+1 < len(expr) {
				buf.WriteByte(expr[i+1])
				i += 2
			} else {
				buf.WriteByte(expr[i])
				i++
			}
		}
		if buf.Len() > 0 {
			toks = append(toks, jpTok{kind: "key", val: buf.String()})
		}
	}
	return toks
}

func evalJSONPath(obj any, expr string) string {
	toks := parseJPTokens(expr)
	cur := []any{obj}
	for _, tk := range toks {
		var nxt []any
		for _, item := range cur {
			if item == nil {
				continue
			}
			if tk.kind == "key" {
				if m := asMap(item); m != nil {
					if v, ok := m[tk.val]; ok {
						nxt = append(nxt, v)
					}
				}
			} else {
				if tk.val == "*" {
					if s := asSlice(item); s != nil {
						nxt = append(nxt, s...)
					} else if m := asMap(item); m != nil {
						for _, v := range m {
							nxt = append(nxt, v)
						}
					}
				} else if n, err := strconv.Atoi(tk.val); err == nil {
					if s := asSlice(item); s != nil && n >= 0 && n < len(s) {
						nxt = append(nxt, s[n])
					}
				}
			}
		}
		cur = nxt
	}
	var out []string
	for _, it := range cur {
		if it != nil {
			out = append(out, asString(it))
		}
	}
	return strings.Join(out, " ")
}

var jpExprRe = regexp.MustCompile(`\{[^{}]+\}`)

func formatJSONPathTemplate(obj any, tpl string) string {
	tpl = strings.ReplaceAll(tpl, `{"\n"}`, "\n")
	tpl = strings.ReplaceAll(tpl, `\n`, "\n")
	return jpExprRe.ReplaceAllStringFunc(tpl, func(m string) string {
		return evalJSONPath(obj, m)
	})
}

func (c *memCluster) computeEndpoints(ns, name string) map[string]any {
	svc := c.Objects["Service/"+ns+"/"+name]
	if svc == nil {
		return nil
	}
	sel := asMap(asMap(svc["spec"])["selector"])
	if len(sel) == 0 {
		return map[string]any{"apiVersion": "v1", "kind": "Endpoints", "metadata": map[string]any{"name": name, "namespace": ns}, "subsets": []any{}}
	}
	var addrs []any
	idx := 10
	for _, o := range c.Objects {
		om := asMap(o["metadata"])
		if asString(om["namespace"]) != ns {
			continue
		}
		switch asString(o["kind"]) {
		case "Deployment":
			lbls := asMap(asMap(asMap(asMap(o["spec"])["template"])["metadata"])["labels"])
			if labelsMatch(lbls, sel) {
				rep := asInt(asMap(o["spec"])["replicas"], 1)
				for i := 0; i < rep; i++ {
					addrs = append(addrs, map[string]any{"ip": fmt.Sprintf("10.42.0.%d", idx)})
					idx++
				}
			}
		case "Pod":
			if labelsMatch(asMap(om["labels"]), sel) {
				addrs = append(addrs, map[string]any{"ip": fmt.Sprintf("10.42.0.%d", idx)})
				idx++
			}
		}
	}
	subsets := []any{}
	if len(addrs) > 0 {
		subsets = append(subsets, map[string]any{"addresses": addrs})
	}
	return map[string]any{"apiVersion": "v1", "kind": "Endpoints", "metadata": map[string]any{"name": name, "namespace": ns}, "subsets": subsets}
}

func labelsMatch(lbls, sel map[string]any) bool {
	for k, v := range sel {
		if asString(lbls[k]) != asString(v) {
			return false
		}
	}
	return true
}

func (c *memCluster) checkRBAC(verb, resource, asUser, ns string) bool {
	if !strings.HasPrefix(asUser, "system:serviceaccount:") {
		return false
	}
	parts := strings.Split(asUser, ":")
	if len(parts) < 4 {
		return false
	}
	saNS, saName := parts[2], parts[3]
	baseRes := strings.Split(resource, ".")[0]
	ruleMatches := func(rule map[string]any) bool {
		vOK := false
		for _, v := range asSlice(rule["verbs"]) {
			if asString(v) == "*" || asString(v) == verb {
				vOK = true
				break
			}
		}
		if !vOK {
			return false
		}
		for _, r := range asSlice(rule["resources"]) {
			rs := asString(r)
			if rs == "*" || rs == resource || rs == baseRes {
				return true
			}
		}
		return false
	}
	subjMatches := func(subjs []any) bool {
		for _, s := range subjs {
			sm := asMap(s)
			if asString(sm["kind"]) == "ServiceAccount" && asString(sm["name"]) == saName {
				sn := asString(sm["namespace"])
				if sn == "" || sn == saNS {
					return true
				}
			}
		}
		return false
	}
	for _, o := range c.Objects {
		switch asString(o["kind"]) {
		case "ClusterRoleBinding":
			if !subjMatches(asSlice(o["subjects"])) {
				continue
			}
			rname := asString(asMap(o["roleRef"])["name"])
			if cr := c.Objects["ClusterRole/"+rname]; cr != nil {
				for _, r := range asSlice(cr["rules"]) {
					if ruleMatches(asMap(r)) {
						return true
					}
				}
			}
		case "RoleBinding":
			if asString(asMap(o["metadata"])["namespace"]) != ns || !subjMatches(asSlice(o["subjects"])) {
				continue
			}
			rref := asMap(o["roleRef"])
			rname := asString(rref["name"])
			key := "Role/" + ns + "/" + rname
			if canonKind(asString(rref["kind"])) == "ClusterRole" {
				key = "ClusterRole/" + rname
			}
			if role := c.Objects[key]; role != nil {
				for _, r := range asSlice(role["rules"]) {
					if ruleMatches(asMap(r)) {
						return true
					}
				}
			}
		}
	}
	return false
}

func deepMergeMap(dst, patch map[string]any) {
	for k, v := range patch {
		if v == nil {
			delete(dst, k)
			continue
		}
		if pm := asMap(v); pm != nil {
			if dm := asMap(dst[k]); dm != nil {
				deepMergeMap(dm, pm)
				continue
			}
		}
		dst[k] = v
	}
}

func (c *memCluster) sortedObjects() []map[string]any {
	keys := make([]string, 0, len(c.Objects))
	for k := range c.Objects {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]map[string]any, 0, len(keys))
	for _, k := range keys {
		out = append(out, c.Objects[k])
	}
	return out
}
