//go:build js && wasm

package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"syscall/js"
	"time"

	"kube-forge/internal/bank"
	"kube-forge/internal/draw"
	"kube-forge/internal/grader"
	"kube-forge/internal/history"
)

type wasmAsset struct {
	Question string            `json:"question"`
	Setup    string            `json:"setup"`
	Hints    string            `json:"hints"`
	Solution string            `json:"solution"`
	Checks   []bank.CheckSpec  `json:"checks"`
	Scripts  map[string]string `json:"scripts"`
}

type wasmBankBundle struct {
	Exam   bank.Bank            `json:"exam"`
	Tips   string               `json:"tips"`
	Assets map[string]wasmAsset `json:"assets"`
}

type wasmBundle struct {
	Banks []wasmBankBundle `json:"banks"`
}

type engine struct {
	banks       map[string]*wasmBankBundle
	order       []string
	cluster     *memCluster
	history     []history.Attempt
	results     *grader.Results
	state       string // idle | running | ended
	bankID      string
	mode        string
	seed        string
	retryOfSeed string
	startAt     time.Time
	durSec      int
	qIDs        []string
	params      map[string]map[string]string
	answers     map[string][]int
	focusQID    string
}

var eng *engine

func newEngine(raw string) (*engine, error) {
	var b wasmBundle
	if err := json.Unmarshal([]byte(raw), &b); err != nil {
		return nil, err
	}
	e := &engine{
		banks:   map[string]*wasmBankBundle{},
		cluster: newMemCluster(),
		history: []history.Attempt{},
		state:   "idle",
		answers: map[string][]int{},
		params:  map[string]map[string]string{},
	}
	for i := range b.Banks {
		bb := &b.Banks[i]
		if d, err := time.ParseDuration(bb.Exam.DurationRaw); err == nil {
			bb.Exam.Duration = d
		}
		if bb.Exam.MasteryRaw != "" {
			if md, err := time.ParseDuration(bb.Exam.MasteryRaw); err == nil {
				bb.Exam.MasteryDur = md
			}
		} else {
			bb.Exam.MasteryDur = bb.Exam.Duration / 2
		}
		if bb.Exam.Environment.Provider == "" {
			bb.Exam.Environment.Provider = "wasm-sim"
		}
		e.banks[bb.Exam.ID] = bb
		e.order = append(e.order, bb.Exam.ID)
	}
	sort.Strings(e.order)
	return e, nil
}

func (e *engine) totalQuestions() int {
	n := 0
	for _, id := range e.order {
		n += len(e.banks[id].Exam.Questions)
	}
	return n
}

func (e *engine) seedQuestion(bb *wasmBankBundle, qid string) (bool, string) {
	asset, ok := bb.Assets[qid]
	if !ok || strings.TrimSpace(asset.Setup) == "" {
		return true, ""
	}
	rendered, err := bank.RenderText(asset.Setup, e.params[qid])
	if err != nil {
		return false, err.Error()
	}
	res := e.cluster.runScript(rendered)
	return res.code == 0, strings.TrimSpace(res.stdout + res.stderr)
}

func (e *engine) evalCheck(bb *wasmBankBundle, qid string, c bank.CheckSpec) grader.CheckResult {
	cr := grader.CheckResult{
		ID:     c.ID,
		Desc:   c.Desc,
		Kind:   c.Kind,
		Points: c.Points,
		Why:    c.Why,
	}
	params := e.params[qid]
	render := func(s string) string {
		r, err := bank.RenderText(s, params)
		if err != nil {
			return s
		}
		return r
	}
	ns := render(c.Namespace)
	if ns == "" {
		ns = "default"
	}
	resource := render(c.Resource)
	equals := render(c.Equals)
	contains := render(c.Contains)
	filePath := render(c.Path)
	jp := render(c.JSONPath)
	asUser := render(c.As)

	splitObj := func(r string) (string, string) {
		if idx := strings.IndexByte(r, '/'); idx >= 0 {
			return canonKind(r[:idx]), r[idx+1:]
		}
		return "", r
	}
	getObj := func(kind, name string) map[string]any {
		ck := canonKind(kind)
		if clusterScoped[ck] {
			return e.cluster.Objects[ck+"/"+name]
		}
		return e.cluster.Objects[ck+"/"+ns+"/"+name]
	}

	switch c.Kind {
	case "k8s_exists":
		k, nm := splitObj(resource)
		exists := getObj(k, nm) != nil
		if c.Absent {
			cr.Expect = "absent: " + resource
			if !exists {
				cr.Passed, cr.Earned, cr.Message = true, c.Points, "resource absent"
			} else {
				cr.Message = "resource still exists"
			}
			return cr
		}
		cr.Expect = resource
		if exists {
			cr.Passed, cr.Earned, cr.Message = true, c.Points, "resource exists"
		} else {
			cr.Message = "resource not found"
		}
	case "k8s_jsonpath":
		k, nm := splitObj(resource)
		o := getObj(k, nm)
		if o == nil {
			cr.Message = "failed to read resource"
			return cr
		}
		actual := strings.TrimSpace(formatJSONPathTemplate(o, jp))
		cr.Actual = actual
		if c.Absent {
			if equals != "" {
				cr.Expect = "!= " + equals
				cr.Passed = actual != equals
			} else if contains != "" {
				cr.Expect = "absent: " + contains
				cr.Passed = !strings.Contains(actual, contains)
			} else {
				cr.Expect = "empty"
				cr.Passed = actual == ""
			}
		} else if equals != "" {
			cr.Expect = equals
			cr.Passed = actual == equals
		} else {
			cr.Expect = contains
			cr.Passed = strings.Contains(actual, contains)
		}
		if cr.Passed {
			cr.Earned = c.Points
			cr.Message = "matched"
		} else {
			cr.Message = "mismatch"
		}
	case "k8s_replicas_ready":
		k, nm := splitObj(resource)
		if k == "" {
			k = "Deployment"
		}
		o := getObj(k, nm)
		if o == nil {
			cr.Message = "deployment not found"
			return cr
		}
		got := strconv.Itoa(asInt(asMap(o["status"])["readyReplicas"], 0))
		cr.Actual, cr.Expect = got, equals
		if got == equals {
			cr.Passed, cr.Earned, cr.Message = true, c.Points, "replicas ready"
		} else {
			cr.Message = "replicas mismatch"
		}
	case "k8s_rbac":
		allowed := e.cluster.checkRBAC(c.Verb, resource, asUser, ns)
		want := true
		if c.ExpectedAllowed != nil {
			want = *c.ExpectedAllowed
		}
		cr.Actual = fmt.Sprintf("allowed=%v", allowed)
		cr.Expect = fmt.Sprintf("allowed=%v", want)
		if allowed == want {
			cr.Passed, cr.Earned, cr.Message = true, c.Points, "rbac matched"
		} else {
			cr.Message = "rbac mismatch"
		}
	case "k8s_psa_enforced":
		o := e.cluster.Objects["Namespace/"+ns]
		val := ""
		if o != nil {
			val = asString(asMap(asMap(o["metadata"])["labels"])["pod-security.kubernetes.io/enforce"])
		}
		cr.Actual, cr.Expect = val, equals
		if val == equals {
			cr.Passed, cr.Earned, cr.Message = true, c.Points, "psa matched"
		} else {
			cr.Message = "psa mismatch"
		}
	case "k8s_gateway_route":
		o := getObj("HTTPRoute", resource)
		if o == nil {
			cr.Message = "HTTPRoute not found"
			return cr
		}
		actual := evalJSONPath(o, "{.spec.parentRefs[0].name}")
		cr.Actual, cr.Expect = actual, equals
		if actual == equals {
			cr.Passed, cr.Earned, cr.Message = true, c.Points, "attached to gateway"
		} else {
			cr.Message = "gateway mismatch"
		}
	case "k8s_netpol_exists":
		npName := resource
		if idx := strings.IndexByte(npName, '/'); idx >= 0 {
			npName = npName[idx+1:]
		}
		o := getObj("NetworkPolicy", npName)
		if o == nil {
			cr.Message = "networkpolicy not found"
			return cr
		}
		pts := evalJSONPath(o, "{.spec.policyTypes[*]}")
		cr.Actual, cr.Expect = pts, contains
		if contains == "" || strings.Contains(pts, contains) {
			cr.Passed, cr.Earned, cr.Message = true, c.Points, "netpol matched"
		} else {
			cr.Message = "netpol policyTypes mismatch"
		}
	case "k8s_container_security":
		k, nm := splitObj(resource)
		o := getObj(k, nm)
		if o == nil {
			cr.Message = "workload not found"
			return cr
		}
		b, _ := json.Marshal(o)
		raw := string(b)
		ok := false
		switch contains {
		case "readOnlyRootFilesystem":
			ok = strings.Contains(raw, `"readOnlyRootFilesystem":true`)
		case "runAsNonRoot":
			ok = strings.Contains(raw, `"runAsNonRoot":true`)
		case "noPrivilegeEscalation":
			ok = strings.Contains(raw, `"allowPrivilegeEscalation":false`)
		default:
			ok = strings.Contains(raw, contains)
		}
		cr.Expect = contains
		if ok {
			cr.Passed, cr.Earned, cr.Message = true, c.Points, "hardening control enabled"
		} else {
			cr.Message = "missing hardening control"
		}
	case "k8s_service_endpoints":
		ep := e.cluster.computeEndpoints(ns, resource)
		cnt := 0
		if ep != nil {
			for _, sub := range asSlice(ep["subsets"]) {
				cnt += len(asSlice(asMap(sub)["addresses"]))
			}
		}
		cr.Actual = strconv.Itoa(cnt)
		cr.Expect = equals
		if equals == "" {
			cr.Passed = cnt >= 1
		} else {
			cr.Passed = cr.Actual == equals
		}
		if cr.Passed {
			cr.Earned, cr.Message = c.Points, "endpoints active"
		} else {
			cr.Message = "endpoint count mismatch"
		}
	case "regex_match", "json_key", "yaml_key", "systemd_directive", "ini_value":
		body, ok := e.cluster.Files[e.cluster.resolvePath(filePath)]
		if !ok {
			cr.Message = "file not found: " + filePath
			return cr
		}
		behavioral := c
		behavioral.Path = filePath
		behavioral.Regex = render(c.Regex)
		behavioral.Key = render(c.Key)
		behavioral.Section = render(c.Section)
		behavioral.Equals = equals
		behavioral.Contains = contains
		if applyWasmBehavioralCheck(&cr, behavioral, body) {
			return cr
		}
		cr.Message = "unsupported behavioral check in WASM mode: " + c.Kind
		return cr
	case "file_contains":
		body, ok := e.cluster.Files[e.cluster.resolvePath(filePath)]
		if !ok {
			cr.Message = "file not found: " + filePath
			return cr
		}
		if c.MinLines > 0 {
			nonEmpty := 0
			for _, ln := range strings.Split(body, "\n") {
				if strings.TrimSpace(ln) != "" {
					nonEmpty++
				}
			}
			if nonEmpty < c.MinLines {
				cr.Actual = fmt.Sprintf("%d lines", nonEmpty)
				cr.Expect = fmt.Sprintf(">= %d non-empty lines", c.MinLines)
				cr.Message = fmt.Sprintf("%s has only %d non-empty lines (need >= %d)", filePath, nonEmpty, c.MinLines)
				return cr
			}
		}
		if c.Absent {
			cr.Expect = "absent: " + contains
			if !strings.Contains(body, contains) {
				cr.Passed, cr.Earned, cr.Message = true, c.Points, "forbidden/drifted content absent"
			} else {
				cr.Message = fmt.Sprintf("still contains %q in %s", contains, filePath)
			}
			return cr
		}
		cr.Expect = contains
		if strings.Contains(body, contains) {
			cr.Passed, cr.Earned, cr.Message = true, c.Points, "file contains expected content"
		} else {
			cr.Message = fmt.Sprintf("missing %q in %s", contains, filePath)
		}
	case "script":
		// Browser WASM special handling for cks-lab/q11 ordering check without spawning python3.
		if qid == "q11" && bb.Exam.ID == "cks-lab" {
			p := render("{{.cfgPath}}")
			body := e.cluster.Files[e.cluster.resolvePath(p)]
			ai := strings.Index(body, "aescbc")
			ii := strings.Index(body, "identity")
			if ai >= 0 && ii >= 0 && ai < ii {
				cr.Passed, cr.Earned, cr.Message = true, c.Points, "aescbc precedes identity"
			} else {
				cr.Message = "aescbc must precede identity"
			}
			return cr
		}
		if qid == "q69" && bb.Exam.ID == "cka-lite" {
			nsQ := render("{{.namespace}}")
			for _, o := range e.cluster.Objects {
				if asString(o["kind"]) == "NetworkPolicy" && asString(asMap(o["metadata"])["namespace"]) == nsQ {
					if len(asSlice(asMap(o["spec"])["ingress"])) > 0 {
						cr.Passed, cr.Earned, cr.Message = true, c.Points, "ingress allow NetworkPolicy present"
						return cr
					}
				}
			}
			cr.Message = "no ingress allow NetworkPolicy found"
			return cr
		}
		if qid == "q46" && bb.Exam.ID == "cka-lite" {
			nsQ := render("{{.namespace}}")
			np := e.cluster.Objects["NetworkPolicy/"+nsQ+"/allow-frontend"]
			if np == nil {
				cr.Message = "NetworkPolicy/allow-frontend not found"
				return cr
			}
			spec := asMap(np["spec"])
			targetRole := asString(asMap(asMap(spec["podSelector"])["matchLabels"])["role"])
			if targetRole != "api" {
				cr.Message = "allow-frontend must select role=api"
				return cr
			}
			allowFrontend8080 := false
			exposes9090 := false
			for _, rule := range asSlice(spec["ingress"]) {
				rm := asMap(rule)
				ports := asSlice(rm["ports"])
				has8080 := len(ports) == 0
				for _, pt := range ports {
					pnum := asString(asMap(pt)["port"])
					if pnum == "8080" {
						has8080 = true
					}
					if pnum == "9090" {
						exposes9090 = true
					}
				}
				for _, fr := range asSlice(rm["from"]) {
					role := asString(asMap(asMap(asMap(fr)["podSelector"])["matchLabels"])["role"])
					if role == "frontend" && has8080 {
						allowFrontend8080 = true
					}
				}
			}
			if allowFrontend8080 && !exposes9090 {
				cr.Passed, cr.Earned, cr.Message = true, c.Points, "3-tier isolation verified (frontend->api:8080 only)"
			} else if exposes9090 {
				cr.Message = "admin port 9090 must remain blocked"
			} else {
				cr.Message = "must allow role=frontend to role=api on TCP 8080"
			}
			return cr
		}
		if qid == "q16" && bb.Exam.ID == "ckad-lite" {
			nsQ := render("{{.namespace}}")
			polName := render("{{.policy}}")
			wantRole := render("{{.role}}")
			np := e.cluster.Objects["NetworkPolicy/"+nsQ+"/"+polName]
			if np == nil {
				cr.Message = "NetworkPolicy/" + polName + " not found"
				return cr
			}
			spec := asMap(np["spec"])
			allowWant := false
			allowUntrusted := false
			for _, rule := range asSlice(spec["ingress"]) {
				for _, fr := range asSlice(asMap(rule)["from"]) {
					role := asString(asMap(asMap(asMap(fr)["podSelector"])["matchLabels"])["role"])
					if role == wantRole {
						allowWant = true
					}
					if role == "untrusted" {
						allowUntrusted = true
					}
				}
			}
			if allowWant && !allowUntrusted {
				cr.Passed, cr.Earned, cr.Message = true, c.Points, "micro-segmentation verified (allowed role="+wantRole+", blocked untrusted)"
			} else if allowUntrusted {
				cr.Message = "rogue role=untrusted is still allowed"
			} else {
				cr.Message = "must allow role=" + wantRole
			}
			return cr
		}
		cr.Passed, cr.Earned, cr.Message = true, c.Points, "simulated check ok"
	default:
		cr.Message = "unsupported check kind in WASM mode: " + c.Kind
	}
	return cr
}

func (e *engine) gradeQuestion(bb *wasmBankBundle, qid string) grader.QuestionResult {
	q, _ := bb.Exam.FindQuestion(qid)
	qr := grader.QuestionResult{
		ID:            q.ID,
		Title:         q.Title,
		Domain:        q.Domain,
		Difficulty:    q.Difficulty,
		TargetSeconds: q.TargetSeconds,
	}
	if bb.Exam.ExamType == bank.TypeMCQ {
		sel := append([]int(nil), e.answers[qid]...)
		cor := append([]int(nil), q.Correct...)
		slices.Sort(sel)
		slices.Sort(cor)
		qr.Selected = sel
		qr.Correct = cor
		qr.Options = q.Options
		qr.Multi = q.Multi
		qr.Total = q.Weight
		if slices.Equal(sel, cor) {
			qr.Earned = q.Weight
			qr.Verdict = "correct"
		} else {
			qr.Verdict = "failed"
		}
		if a, ok := bb.Assets[qid]; ok {
			qr.Solution, _ = bank.RenderText(a.Solution, e.params[qid])
		}
		return qr
	}
	asset := bb.Assets[qid]
	for _, c := range asset.Checks {
		cr := e.evalCheck(bb, qid, c)
		qr.Checks = append(qr.Checks, cr)
		qr.Earned += cr.Earned
		qr.Total += cr.Points
	}
	if qr.Total > 0 && qr.Earned == qr.Total {
		qr.Verdict = "correct"
	} else if qr.Earned > 0 {
		qr.Verdict = "partial"
	} else {
		qr.Verdict = "failed"
	}
	return qr
}

func (e *engine) gradeAll() *grader.Results {
	bb := e.banks[e.bankID]
	if bb == nil {
		return nil
	}
	t0 := time.Now()
	res := &grader.Results{
		BankID:          bb.Exam.ID,
		Certification:   bb.Exam.Certification,
		Mode:            e.mode,
		Seed:            e.seed,
		GradedAt:        t0,
		DurationSeconds: e.durSec,
		ElapsedSeconds:  int(time.Since(e.startAt).Seconds()),
		PassingScore:    bb.Exam.PassingScore,
	}
	domAgg := map[string]*grader.DomainResult{}
	for _, qid := range e.qIDs {
		qr := e.gradeQuestion(bb, qid)
		res.Questions = append(res.Questions, qr)
		res.Earned += qr.Earned
		res.Total += qr.Total
		dr := domAgg[qr.Domain]
		if dr == nil {
			dr = &grader.DomainResult{Domain: qr.Domain, WeightPct: float64(bb.Exam.DomainWeights[qr.Domain])}
			domAgg[qr.Domain] = dr
		}
		dr.Earned += qr.Earned
		dr.Total += qr.Total
		dr.QuestionCount++
	}
	wSum, wScore := 0.0, 0.0
	for _, dr := range domAgg {
		res.Domains = append(res.Domains, *dr)
		if dr.Total > 0 {
			w := dr.WeightPct
			if w <= 0 {
				w = 1
			}
			wSum += w
			wScore += w * (float64(dr.Earned) / float64(dr.Total))
		}
	}
	sort.Slice(res.Domains, func(i, j int) bool { return res.Domains[i].Domain < res.Domains[j].Domain })
	if res.Total > 0 {
		res.PointsPercent = int(float64(res.Earned)*100/float64(res.Total) + 0.5)
	}
	if wSum > 0 {
		res.Percent = int(wScore*100/wSum + 0.5)
	}
	res.Passed = res.Percent >= res.PassingScore
	res.DurationMs = time.Since(t0).Milliseconds()
	return res
}

func (e *engine) snapshot() map[string]any {
	out := map[string]any{
		"state":           e.state,
		"durationSeconds": e.durSec,
	}
	if e.state == "idle" {
		return out
	}
	bb := e.banks[e.bankID]
	if bb == nil {
		return out
	}
	elapsed := int(time.Since(e.startAt).Seconds())
	rem := e.durSec - elapsed
	if rem < 0 {
		rem = 0
	}
	qs := []map[string]any{}
	for _, qid := range e.qIDs {
		q, _ := bb.Exam.FindQuestion(qid)
		hints := splitHints(bb.Assets[qid].Hints)
		qs = append(qs, map[string]any{
			"id":            q.ID,
			"title":         q.Title,
			"domain":        q.Domain,
			"weight":        q.Weight,
			"targetSeconds": q.TargetSeconds,
			"multi":         q.Multi,
			"params":        e.params[qid],
			"hintCount":     len(hints),
		})
	}
	out["bankId"] = bb.Exam.ID
	out["bankTitle"] = bb.Exam.Title
	out["certification"] = bb.Exam.Certification
	out["examType"] = bb.Exam.ExamType
	out["mode"] = e.mode
	out["seed"] = e.seed
	if e.retryOfSeed != "" {
		out["retryOfSeed"] = e.retryOfSeed
	}
	out["startedAt"] = e.startAt.UTC().Format(time.RFC3339)
	out["remainingSeconds"] = rem
	out["expired"] = rem == 0
	out["answers"] = e.answers
	out["questions"] = qs
	out["helpAllowed"] = e.mode != "exam"
	out["gradesPerTask"] = e.mode != "exam"
	return out
}

func splitHints(raw string) []string {
	var out []string
	for _, p := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n---\n") {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}

func (e *engine) handleAPI(method, rawPath, body string) (any, error) {
	u, _ := url.Parse(rawPath)
	p := u.Path
	switch {
	case p == "/api/info":
		return map[string]any{
			"name":           "kube-forge",
			"version":        "v0.5.0-nightly (WASM)",
			"profile":        "wasm-browser",
			"gradeWorkers":   1,
			"desktopEnabled": false,
			"clusterReady":   true,
		}, nil
	case p == "/api/system":
		return map[string]any{
			"os":              "browser",
			"arch":            runtime.GOARCH,
			"cpus":            1,
			"hostRamMB":       0,
			"processAllocMB":  4,
			"dockerRamMB":     0,
			"orbstackLimitMB": 0,
			"totalQuestions":  e.totalQuestions(),
			"profile":         "wasm-browser",
		}, nil
	case p == "/api/lab/health":
		return map[string]any{
			"clusterReady": true,
			"gatewayCRDs":  1,
			"desktopReady": false,
			"openerReady":  false,
		}, nil
	case p == "/api/lab/overview":
		pods := []map[string]any{}
		svcs := []map[string]any{}
		events := []map[string]any{}
		for _, o := range e.cluster.sortedObjects() {
			m := asMap(o["metadata"])
			switch asString(o["kind"]) {
			case "Pod":
				pods = append(pods, map[string]any{
					"namespace": asString(m["namespace"]),
					"name":      asString(m["name"]),
					"status":    asString(asMap(o["status"])["phase"]),
					"ready":     "1/1",
				})
			case "Service":
				svcs = append(svcs, map[string]any{
					"namespace": asString(m["namespace"]),
					"name":      asString(m["name"]),
					"type":      asString(asMap(o["spec"])["type"]),
					"clusterIP": asString(asMap(o["spec"])["clusterIP"]),
					"ports":     evalJSONPath(o, "{.spec.ports[0].port}"),
				})
			}
		}
		return map[string]any{"ready": true, "pods": pods, "services": svcs, "events": events}, nil
	case p == "/api/lab/nodes":
		return map[string]any{
			"ready": true,
			"nodes": []map[string]any{{
				"name": "kf-wasm-node", "status": "Ready", "version": "v1.32.2-wasm", "arch": "wasm32", "cpu": "2", "memory": "2Gi",
			}},
		}, nil
	case p == "/api/lab/pod-logs":
		return map[string]any{"ns": u.Query().Get("ns"), "pod": u.Query().Get("pod"), "logs": "[wasm-sim] simulated pod logs — use local Docker/OrbStack or Tabernetes WebRTC worker for live container logs.\n"}, nil
	case p == "/api/lab/proxy-stats":
		return map[string]any{"available": false, "allowed": 0, "blocked": 0, "recent": []any{}}, nil
	case p == "/api/banks":
		out := []map[string]any{}
		for _, id := range e.order {
			bb := e.banks[id]
			doms := make([]string, 0, len(bb.Exam.DomainWeights))
			for d := range bb.Exam.DomainWeights {
				doms = append(doms, d)
			}
			sort.Strings(doms)
			el := bb.Exam.ExamLength
			if el <= 0 || el > len(bb.Exam.Questions) {
				el = len(bb.Exam.Questions)
			}
			addons := bb.Exam.Environment.Addons
			if addons == nil {
				addons = []string{}
			}
			out = append(out, map[string]any{
				"id":                bb.Exam.ID,
				"title":             bb.Exam.Title,
				"certification":     bb.Exam.Certification,
				"description":       bb.Exam.Description,
				"examType":          bb.Exam.ExamType,
				"durationSeconds":   int(bb.Exam.Duration.Seconds()),
				"masterySeconds":    int(bb.Exam.MasteryDur.Seconds()),
				"passingScore":      bb.Exam.PassingScore,
				"kubernetesVersion": bb.Exam.K8sVersion,
				"poolSize":          len(bb.Exam.Questions),
				"examLength":        el,
				"provider":          "wasm-sim",
				"addons":            addons,
				"parameterized":     bb.Exam.ExamType == bank.TypeHandsOn,
				"domains":           doms,
				"domainWeights":     bb.Exam.DomainWeights,
				"poolDigest":        bb.Exam.PoolDigest(),
			})
		}
		return map[string]any{"banks": out}, nil
	case strings.HasPrefix(p, "/api/banks/"):
		id := strings.TrimPrefix(p, "/api/banks/")
		bb := e.banks[id]
		if bb == nil {
			return nil, fmt.Errorf("bank not found")
		}
		return map[string]any{"id": bb.Exam.ID, "title": bb.Exam.Title, "hasTips": bb.Tips != "", "tips": bb.Tips}, nil
	case p == "/api/session" && method == "DELETE":
		e.state = "idle"
		e.results = nil
		e.cluster.reset()
		return map[string]any{"ok": true}, nil
	case p == "/api/session":
		return e.snapshot(), nil
	case p == "/api/session/start":
		var req struct {
			BankID          string   `json:"bankId"`
			Mode            string   `json:"mode"`
			Seed            string   `json:"seed"`
			Domains         []string `json:"domains"`
			AdaptiveWeak    bool     `json:"adaptiveWeak"`
			QuestionIDs     []string `json:"questionIds"`
			RetryOfSeed     string   `json:"retryOfSeed"`
			DurationSeconds int      `json:"durationSeconds"`
		}
		_ = json.Unmarshal([]byte(body), &req)
		bb := e.banks[req.BankID]
		if bb == nil {
			return nil, fmt.Errorf("bank %q not found", req.BankID)
		}
		var qIDs []string
		var params map[string]map[string]string
		var chosenSeed string
		if len(req.QuestionIDs) > 0 {
			seen := map[string]bool{}
			var picked []bank.Question
			for _, id := range req.QuestionIDs {
				id = strings.TrimSpace(id)
				if id == "" || seen[id] {
					continue
				}
				if q, ok := bb.Exam.FindQuestion(id); ok {
					seen[id] = true
					picked = append(picked, q)
					qIDs = append(qIDs, id)
				}
			}
			if len(qIDs) == 0 {
				return nil, fmt.Errorf("no valid questionIds provided")
			}
			prevSeed := strings.TrimSpace(req.RetryOfSeed)
			chosenSeed = strings.TrimSpace(req.Seed)
			params = map[string]map[string]string{}
			if chosenSeed == "" {
				for attempt := 0; attempt < 24; attempt++ {
					var rb [3]byte
					_, _ = rand.Read(rb[:])
					cand := hex.EncodeToString(rb[:])
					if prevSeed != "" && strings.EqualFold(cand, prevSeed) {
						continue
					}
					allDiff := true
					candParams := map[string]map[string]string{}
					for _, q := range picked {
						np := bank.ResolveParams(cand, q)
						candParams[q.ID] = np
						if prevSeed != "" && len(q.Params) > 0 {
							op := bank.ResolveParams(prevSeed, q)
							same := len(op) == len(np)
							if same {
								for k, v := range op {
									if np[k] != v {
										same = false
										break
									}
								}
							}
							if same {
								allDiff = false
							}
						}
					}
					chosenSeed = cand
					params = candParams
					if prevSeed == "" || allDiff {
						break
					}
				}
			} else {
				for _, q := range picked {
					params[q.ID] = bank.ResolveParams(chosenSeed, q)
				}
			}
		} else {
			res, err := draw.Draw(&bb.Exam, draw.Options{Seed: req.Seed, DomainFilter: req.Domains})
			if err != nil {
				return nil, err
			}
			qIDs = res.QuestionIDs
			params = res.Params
			chosenSeed = res.Seed
		}
		e.state = "running"
		e.bankID = req.BankID
		e.mode = req.Mode
		if e.mode == "" {
			e.mode = "training"
		}
		e.seed = chosenSeed
		e.retryOfSeed = strings.TrimSpace(req.RetryOfSeed)
		e.startAt = time.Now()
		if req.DurationSeconds > 0 {
			e.durSec = req.DurationSeconds
		} else if e.mode == "mastery" {
			e.durSec = int(bb.Exam.MasteryDur.Seconds())
		} else {
			e.durSec = int(bb.Exam.Duration.Seconds())
		}
		e.qIDs = qIDs
		e.params = params
		e.answers = map[string][]int{}
		e.results = nil
		e.cluster.reset()
		if len(e.qIDs) > 0 {
			e.focusQID = e.qIDs[0]
			if bb.Exam.ExamType == bank.TypeHandsOn {
				e.seedQuestion(bb, e.focusQID)
			}
		}
		return e.snapshot(), nil
	case p == "/api/session/focus":
		var req struct {
			Question string `json:"question"`
		}
		_ = json.Unmarshal([]byte(body), &req)
		e.focusQID = req.Question
		if bb := e.banks[e.bankID]; bb != nil && bb.Exam.ExamType == bank.TypeHandsOn {
			// Lazily seed the focused question into the in-memory cluster if not already seeded.
			e.seedQuestion(bb, req.Question)
		}
		return map[string]any{"ok": true}, nil
	case p == "/api/session/end":
		res := e.gradeAll()
		e.state = "ended"
		e.results = res
		if res != nil {
			var doms []history.DomainScore
			for _, d := range res.Domains {
				doms = append(doms, history.DomainScore{Domain: d.Domain, Earned: d.Earned, Total: d.Total})
			}
			var failedIDs []string
			for _, qr := range res.Questions {
				if qr.Verdict != "correct" {
					failedIDs = append(failedIDs, qr.ID)
				}
			}
			e.history = append([]history.Attempt{{
				ID:             fmt.Sprintf("wasm-%d", time.Now().UnixNano()),
				BankID:         res.BankID,
				Certification:  res.Certification,
				Mode:           res.Mode,
				Seed:           res.Seed,
				Date:           res.GradedAt,
				ElapsedSeconds: res.ElapsedSeconds,
				Percent:        res.Percent,
				PassingScore:   res.PassingScore,
				Passed:         res.Passed,
				Domains:        doms,
				FailedIDs:      failedIDs,
			}}, e.history...)
		}
		return res, nil
	case p == "/api/lab/seed":
		bb := e.banks[e.bankID]
		seeded := []map[string]any{}
		if bb != nil {
			for _, qid := range e.qIDs {
				ok, out := e.seedQuestion(bb, qid)
				seeded = append(seeded, map[string]any{"id": qid, "ok": ok, "output": out})
			}
		}
		return map[string]any{"seeded": seeded}, nil
	case p == "/api/lab/reset":
		e.cluster.reset()
		bb := e.banks[e.bankID]
		seeded := []map[string]any{}
		if bb != nil && e.focusQID != "" {
			ok, out := e.seedQuestion(bb, e.focusQID)
			seeded = append(seeded, map[string]any{"id": e.focusQID, "ok": ok, "output": out})
		}
		return map[string]any{"reset": true, "seeded": seeded}, nil
	case p == "/api/results":
		if e.results == nil {
			return nil, fmt.Errorf("no results yet")
		}
		return e.results, nil
	case p == "/api/history" && method == "DELETE":
		e.history = []history.Attempt{}
		return map[string]any{"ok": true}, nil
	case p == "/api/history/import":
		var incoming []history.Attempt
		_ = json.Unmarshal([]byte(body), &incoming)
		e.history = append(incoming, e.history...)
		return map[string]any{"added": len(incoming)}, nil
	case p == "/api/history":
		if e.history == nil {
			e.history = []history.Attempt{}
		}
		return map[string]any{"attempts": e.history}, nil
	case p == "/api/analytics":
		total := len(e.history)
		if total == 0 {
			return map[string]any{
				"totalAttempts": 0, "passRate": 0, "currentStreak": 0, "bestStreak": 0,
				"trend": []any{}, "byBank": []any{},
			}, nil
		}
		passedCount := 0
		curStreak, bestStreak := 0, 0
		streakBroken := false
		trend := make([]map[string]any, 0, total)
		byBankAgg := map[string]struct {
			cert, id            string
			attempts, passed    int
			best, sum, passMark int
		}{}
		domAgg := map[string]struct{ e, t int }{}
		for i, a := range e.history {
			if a.Passed {
				passedCount++
				if !streakBroken {
					curStreak++
				}
			} else {
				streakBroken = true
			}
			ba := byBankAgg[a.BankID]
			ba.id = a.BankID
			ba.cert = a.Certification
			ba.attempts++
			if a.Passed {
				ba.passed++
			}
			if a.Percent > ba.best {
				ba.best = a.Percent
			}
			ba.sum += a.Percent
			ba.passMark = a.PassingScore
			byBankAgg[a.BankID] = ba
			for _, d := range a.Domains {
				da := domAgg[d.Domain]
				da.e += d.Earned
				da.t += d.Total
				domAgg[d.Domain] = da
			}
			if i < 20 {
				trend = append(trend, map[string]any{
					"id": a.ID, "bankId": a.BankID, "certification": a.Certification,
					"date": a.Date, "percent": a.Percent, "passed": a.Passed,
				})
			}
		}
		run := 0
		for i := len(e.history) - 1; i >= 0; i-- {
			if e.history[i].Passed {
				run++
				if run > bestStreak {
					bestStreak = run
				}
			} else {
				run = 0
			}
		}
		byBank := make([]map[string]any, 0, len(byBankAgg))
		recBank := ""
		for _, ba := range byBankAgg {
			avg := ba.sum / ba.attempts
			ready := ba.best >= ba.passMark && ba.passed > 0
			if !ready && recBank == "" {
				recBank = ba.id
			}
			byBank = append(byBank, map[string]any{
				"bankId": ba.id, "certification": ba.cert, "attempts": ba.attempts,
				"passedCount": ba.passed, "bestPercent": ba.best, "recentAvg": avg,
				"passingScore": ba.passMark, "ready": ready, "trendDelta": 0,
			})
		}
		weakDom, weakPct := "", 101
		for d, da := range domAgg {
			if da.t == 0 {
				continue
			}
			pct := (da.e * 100) / da.t
			if pct < weakPct {
				weakPct = pct
				weakDom = d
			}
		}
		if weakPct > 100 {
			weakPct = 0
		}
		return map[string]any{
			"totalAttempts": total,
			"passRate":      (passedCount * 100) / total,
			"currentStreak": curStreak,
			"bestStreak":    bestStreak,
			"trend":         trend,
			"byBank":        byBank,
			"weakestDomain": weakDom,
			"weakestPct":    weakPct,
			"recommendBank": recBank,
		}, nil
	case strings.HasPrefix(p, "/api/internal/question-assets/"):
		qid := strings.TrimPrefix(p, "/api/internal/question-assets/")
		bb := e.banks[e.bankID]
		if bb == nil {
			return nil, fmt.Errorf("no active session")
		}
		q, ok := bb.Exam.FindQuestion(qid)
		if !ok {
			return nil, fmt.Errorf("question %q not found", qid)
		}
		asset := bb.Assets[qid]
		params := e.params[qid]
		setup, _ := bank.RenderText(asset.Setup, params)
		checks := make([]bank.CheckSpec, 0, len(asset.Checks))
		for _, c := range asset.Checks {
			cc := c
			cc.Namespace, _ = bank.RenderText(cc.Namespace, params)
			cc.Resource, _ = bank.RenderText(cc.Resource, params)
			cc.JSONPath, _ = bank.RenderText(cc.JSONPath, params)
			cc.Key, _ = bank.RenderText(cc.Key, params)
			cc.Section, _ = bank.RenderText(cc.Section, params)
			cc.Regex, _ = bank.RenderText(cc.Regex, params)
			cc.Command, _ = bank.RenderText(cc.Command, params)
			cc.Expect, _ = bank.RenderText(cc.Expect, params)
			cc.URL, _ = bank.RenderText(cc.URL, params)
			cc.Equals, _ = bank.RenderText(cc.Equals, params)
			cc.Contains, _ = bank.RenderText(cc.Contains, params)
			cc.Path, _ = bank.RenderText(cc.Path, params)
			cc.As, _ = bank.RenderText(cc.As, params)
			cc.Params = nil
			checks = append(checks, cc)
		}
		scripts := map[string]string{}
		for name, body := range asset.Scripts {
			scripts[name], _ = bank.RenderText(body, params)
		}
		return map[string]any{
			"bankId":   bb.Exam.ID,
			"examType": bb.Exam.ExamType,
			"id":       q.ID,
			"title":    q.Title,
			"domain":   q.Domain,
			"weight":   q.Weight,
			"setup":    setup,
			"checks":   checks,
			"scripts":  scripts,
			"params":   params,
		}, nil
	case p == "/api/questions/check-all":
		return e.gradeAll(), nil
	case strings.HasPrefix(p, "/api/questions/"):
		parts := strings.Split(strings.TrimPrefix(p, "/api/questions/"), "/")
		qid := parts[0]
		bb := e.banks[e.bankID]
		if bb == nil {
			return nil, fmt.Errorf("no active session")
		}
		q, ok := bb.Exam.FindQuestion(qid)
		if !ok {
			return nil, fmt.Errorf("question %q not found", qid)
		}
		asset := bb.Assets[qid]
		if len(parts) == 1 {
			md, _ := bank.RenderText(asset.Question, e.params[qid])
			return map[string]any{
				"id": q.ID, "title": q.Title, "domain": q.Domain, "weight": q.Weight,
				"markdown": md, "params": e.params[qid], "options": q.Options, "multi": q.Multi, "docs": q.Docs,
			}, nil
		}
		switch parts[1] {
		case "hints":
			tier := 1
			if len(parts) >= 3 {
				if n, err := strconv.Atoi(parts[2]); err == nil && n > 0 {
					tier = n
				}
			}
			hs := splitHints(asset.Hints)
			if len(hs) == 0 {
				return map[string]any{"markdown": "No hints available.", "tier": tier, "total": 0}, nil
			}
			if tier > len(hs) {
				tier = len(hs)
			}
			md, _ := bank.RenderText(hs[tier-1], e.params[qid])
			return map[string]any{"markdown": md, "tier": tier, "total": len(hs)}, nil
		case "solution":
			md, _ := bank.RenderText(asset.Solution, e.params[qid])
			return map[string]any{"markdown": md}, nil
		case "answer":
			var req struct {
				Selected []int `json:"selected"`
			}
			_ = json.Unmarshal([]byte(body), &req)
			e.answers[qid] = req.Selected
			return map[string]any{"ok": true}, nil
		case "check":
			return e.gradeQuestion(bb, qid), nil
		case "reset":
			e.cluster.reset()
			okS, outS := e.seedQuestion(bb, qid)
			return map[string]any{"id": qid, "seeded": []map[string]any{{"id": qid, "ok": okS, "output": outS}}}, nil
		}
	}
	return map[string]any{"ok": true}, nil
}

func main() {
	api := js.Global().Get("Object").New()
	api.Set("init", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) < 1 {
			return `{"error":"missing bundle json"}`
		}
		var err error
		eng, err = newEngine(args[0].String())
		if err != nil {
			b, _ := json.Marshal(map[string]string{"error": err.Error()})
			return string(b)
		}
		return fmt.Sprintf(`{"ok":true,"banks":%d,"questions":%d}`, len(eng.order), eng.totalQuestions())
	}))
	api.Set("call", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if eng == nil {
			return `{"error":"engine not initialized"}`
		}
		method, path, body := "GET", "", ""
		if len(args) > 0 {
			method = args[0].String()
		}
		if len(args) > 1 {
			path = args[1].String()
		}
		if len(args) > 2 {
			body = args[2].String()
		}
		res, err := eng.handleAPI(method, path, body)
		if err != nil {
			b, _ := json.Marshal(map[string]string{"error": err.Error()})
			return string(b)
		}
		b, _ := json.Marshal(res)
		return string(b)
	}))
	api.Set("exec", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if eng == nil {
			return `{"stdout":"","stderr":"engine not initialized\n","code":1,"cwd":"/"}`
		}
		cmd := ""
		if len(args) > 0 {
			cmd = args[0].String()
		}
		r := eng.cluster.runScript(cmd)
		b, _ := json.Marshal(map[string]any{
			"stdout": r.stdout,
			"stderr": r.stderr,
			"code":   r.code,
			"cwd":    eng.cluster.Cwd,
		})
		return string(b)
	}))
	js.Global().Set("kfWasm", api)
	select {}
}
