package server

import (
	"crypto/rand"
	"encoding/json"
	"math/big"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"kube-forge/internal/bank"
	"kube-forge/internal/diff"
)

func resolveLabRoot(stateDir string) string {
	if env := strings.TrimSpace(os.Getenv("KF_LAB_ROOT")); env != "" {
		return env
	}
	if err := os.MkdirAll("/opt/course", 0o755); err == nil {
		testFile := filepath.Join("/opt/course", ".kf-write-test")
		if f, err := os.Create(testFile); err == nil {
			_ = f.Close()
			_ = os.Remove(testFile)
			return "/opt/course"
		}
	}
	dir := filepath.Join(stateDir, "course")
	_ = os.MkdirAll(dir, 0o755)
	return dir
}

// GET /api/system/file?path=...
func (s *Server) handleSystemFileGet(w http.ResponseWriter, r *http.Request) {
	p := strings.TrimSpace(r.URL.Query().Get("path"))
	if p == "" {
		writeErr(w, http.StatusBadRequest, "path query parameter required")
		return
	}
	content, err := s.diff.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			writeErr(w, http.StatusNotFound, "file not found")
			return
		}
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	abs, _ := s.diff.ResolveSafe(p)
	writeJSON(w, http.StatusOK, map[string]any{
		"path":    abs,
		"content": content,
	})
}

// GET /api/system/file/diff?path=...
func (s *Server) handleSystemFileDiff(w http.ResponseWriter, r *http.Request) {
	p := strings.TrimSpace(r.URL.Query().Get("path"))
	if p == "" {
		writeErr(w, http.StatusBadRequest, "path query parameter required")
		return
	}
	d, err := s.diff.UnifiedDiff(p)
	if err != nil {
		if os.IsNotExist(err) {
			writeErr(w, http.StatusNotFound, "file not found")
			return
		}
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, d)
}

// canonicalLabPath maps paths under a local non-/opt/course lab root to /opt/course/...
// so staged file lists deduplicate cleanly against /opt/course/... references in question prompts.
func canonicalLabPath(root, p string) string {
	cleanRoot := filepath.Clean(root)
	cleanP := filepath.Clean(p)
	if cleanRoot != "" && cleanRoot != "/opt/course" && strings.HasPrefix(cleanP, cleanRoot+string(os.PathSeparator)) {
		return "/opt/course/" + filepath.ToSlash(strings.TrimPrefix(cleanP, cleanRoot+string(os.PathSeparator)))
	}
	return p
}

// GET /api/system/diff-summary
func (s *Server) handleSystemDiffSummary(w http.ResponseWriter, _ *http.Request) {
	root := s.diff.RootDir()
	rawFiles := s.diff.ChangedFiles()
	files := make([]diff.ChangedFile, len(rawFiles))
	for i, f := range rawFiles {
		f.Path = canonicalLabPath(root, f.Path)
		files[i] = f
	}
	rawAll, _ := s.diff.ListFiles()
	seen := make(map[string]bool, len(rawAll))
	all := make([]string, 0, len(rawAll))
	for _, p := range rawAll {
		cp := canonicalLabPath(root, p)
		if !seen[cp] {
			seen[cp] = true
			all = append(all, cp)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"rootDir": root,
		"count":   len(files),
		"files":   files,
		"all":     all,
	})
}

// PUT /api/system/file
func (s *Server) handleSystemFilePut(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path    string `json:"path"`
		Content string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Path) == "" {
		writeErr(w, http.StatusBadRequest, "path and content required")
		return
	}
	if err := s.diff.WriteFile(req.Path, req.Content); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	d, _ := s.diff.UnifiedDiff(req.Path)
	changed := s.diff.ChangedFiles()
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"path":    d.Path,
		"diff":    d,
		"count":   len(changed),
		"changed": changed,
	})
}

// GET /api/srs/due
func (s *Server) handleSRSDue(w http.ResponseWriter, _ *http.Request) {
	items := s.history.ComputeDueSRS(time.Now().UTC())
	dueCount := 0
	for _, it := range items {
		if it.DueNow {
			dueCount++
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"dueCount": dueCount,
		"items":    items,
	})
}

type roadmapTrack struct {
	ID            string   `json:"id"`
	Title         string   `json:"title"`
	Description   string   `json:"description"`
	Level         string   `json:"level"`
	EstimatedHrs  int      `json:"estimatedHours"`
	LabCount      int      `json:"labCount"`
	ProgressPct   int      `json:"progressPct"`
	BestScore     int      `json:"bestScore"`
	Ready         bool     `json:"ready"`
	Banks         []string `json:"banks"`
	Prerequisites []string `json:"prerequisites"`
}

// GET /api/roadmaps
func (s *Server) handleRoadmaps(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	passingByBank := map[string]int{}
	countByBank := map[string]int{}
	for id, b := range s.banks {
		passingByBank[id] = b.PassingScore
		countByBank[id] = len(b.Questions)
	}
	s.mu.RUnlock()

	an := s.history.ComputeAnalytics(passingByBank)
	byID := map[string]struct {
		best  int
		ready bool
	}{}
	for _, br := range an.ByBank {
		byID[br.BankID] = struct {
			best  int
			ready bool
		}{best: br.BestPercent, ready: br.Ready}
	}

	avg := func(ids []string) (int, int, int, bool) {
		sum, best, labs := 0, 0, 0
		readyAll := true
		for _, id := range ids {
			labs += countByBank[id]
			st := byID[id]
			sum += st.best
			if st.best > best {
				best = st.best
			}
			if !st.ready {
				readyAll = false
			}
		}
		if len(ids) == 0 {
			return 0, 0, 0, false
		}
		return sum / len(ids), best, labs, readyAll
	}

	tracks := []struct {
		id, title, desc, level string
		hrs                    int
		banks, prereqs         []string
	}{
		{"foundations", "Cloud-Native Foundations", "Master Kubernetes architecture, objects, and security concepts before hands-on labs.", "Associate", 12, []string{"kcna-original", "kcsa-original"}, []string{}},
		{"developer", "Application Developer (CKAD)", "Build, debug, configure, and expose cloud-native workloads with Gateway API & NetworkPolicies.", "Practitioner", 18, []string{"ckad-lite"}, []string{"kcna-original"}},
		{"admin", "Cluster Administrator (CKA)", "Operate, troubleshoot, upgrade, and recover real Kubernetes clusters at exam speed.", "Professional", 35, []string{"cka-lite"}, []string{"kcna-original"}},
		{"security", "Security Specialist (CKS)", "Harden supply chain, RBAC, runtime policies, audit trails, PSA, and pod sandboxing.", "Specialist", 30, []string{"cks-lab"}, []string{"cka-lite", "kcsa-original"}},
		{"sre-capstone", "Principal SRE Capstone", "Triage 20 chained multi-file, multi-resource SEV-1 production outages under pressure.", "Principal", 25, []string{"capstone-incidents"}, []string{"cka-lite", "cks-lab"}},
	}

	out := make([]roadmapTrack, 0, len(tracks))
	for _, tr := range tracks {
		pct, best, labs, ready := avg(tr.banks)
		out = append(out, roadmapTrack{
			ID:            tr.id,
			Title:         tr.title,
			Description:   tr.desc,
			Level:         tr.level,
			EstimatedHrs:  tr.hrs,
			LabCount:      labs,
			ProgressPct:   pct,
			BestScore:     best,
			Ready:         ready,
			Banks:         tr.banks,
			Prerequisites: tr.prereqs,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"tracks": out})
}

// ---------- Rich Topology & Chaos Engine ----------

type topoNode struct {
	ID           string   `json:"id"`
	Label        string   `json:"label"`
	Role         string   `json:"role"`
	Status       string   `json:"status"` // up | degraded | down
	X            int      `json:"x"`
	Y            int      `json:"y"`
	Detail       string   `json:"detail"`
	Namespace    string   `json:"namespace"`
	Kind         string   `json:"kind"`
	LatencyMs    int      `json:"latencyMs"`
	ErrorRatePct float64  `json:"errorRatePct"`
	RPS          int      `json:"rps"`
	DiagCommands []string `json:"diagCommands"`
	RootCauses   []string `json:"rootCauses"`
	RelatedLab   string   `json:"relatedLab"`
}

type topoEdge struct {
	From          string  `json:"from"`
	To            string  `json:"to"`
	Label         string  `json:"label"`
	Status        string  `json:"status"` // up | degraded | down
	LatencyMs     int     `json:"latencyMs"`
	RPS           int     `json:"rps"`
	PacketLossPct float64 `json:"packetLossPct"`
}

type chaosDrill struct {
	ID             string   `json:"id"`
	Title          string   `json:"title"`
	Target         string   `json:"target"`
	Category       string   `json:"category"`
	Severity       string   `json:"severity"` // SEV-1 | SEV-2
	Active         bool     `json:"active"`
	Hint           string   `json:"hint"`
	BlastRadius    []string `json:"blastRadius"`
	RemediationCmd string   `json:"remediationCmd"`
	RelatedLab     string   `json:"relatedLab"`
	MTTRTargetSec  int      `json:"mttrTargetSec"`
}

type chaosEvent struct {
	Time     string `json:"time"`
	Kind     string `json:"kind"` // inject | cascade | heal | probe | mttr | preset
	Message  string `json:"message"`
	Severity string `json:"severity"` // info | warn | error | ok
}

type topoSummary struct {
	HealthyNodes  int     `json:"healthyNodes"`
	DegradedNodes int     `json:"degradedNodes"`
	DownNodes     int     `json:"downNodes"`
	TotalNodes    int     `json:"totalNodes"`
	AvgLatencyMs  int     `json:"avgLatencyMs"`
	ErrorRatePct  float64 `json:"errorRatePct"`
	ActiveCount   int     `json:"activeCount"`
	ClusterLive   bool    `json:"clusterLive"`
	IncidentSince string  `json:"incidentSince,omitempty"`
}

type probeHop struct {
	Node      string `json:"node"`
	Label     string `json:"label"`
	Status    string `json:"status"` // ok | slow | failed | skipped
	LatencyMs int    `json:"latencyMs"`
	Detail    string `json:"detail"`
}

type probeResult struct {
	OK        bool       `json:"ok"`
	HTTPCode  int        `json:"httpCode"`
	TotalMs   int        `json:"totalMs"`
	Summary   string     `json:"summary"`
	CheckedAt string     `json:"checkedAt"`
	Hops      []probeHop `json:"hops"`
}

func (s *Server) appendChaosEventLocked(kind, severity, message string) {
	s.chaosEvents = append([]chaosEvent{{
		Time:     time.Now().UTC().Format("15:04:05"),
		Kind:     kind,
		Severity: severity,
		Message:  message,
	}}, s.chaosEvents...)
	if len(s.chaosEvents) > 30 {
		s.chaosEvents = s.chaosEvents[:30]
	}
}

func (s *Server) buildTopologySnapshot() (nodes []topoNode, edges []topoEdge, drills []chaosDrill, summary topoSummary, events []chaosEvent) {
	s.chaosMu.RLock()
	active := make(map[string]bool, len(s.activeChaos))
	for k, v := range s.activeChaos {
		active[k] = v
	}
	incidentSince := s.chaosSince
	events = append([]chaosEvent(nil), s.chaosEvents...)
	s.chaosMu.RUnlock()
	if events == nil {
		events = []chaosEvent{}
	}

	resolveNode := func(id string) (status string, lat int, errPct float64, rps int, causes []string) {
		status = "up"
		lat = 4
		errPct = 0.0
		rps = 420
		addCause := func(msg string) { causes = append(causes, msg) }
		setWorst := func(next string) {
			if next == "down" || (next == "degraded" && status == "up") {
				status = next
			}
		}

		switch id {
		case "gateway":
			lat, rps = 6, 480
			if active["gateway-down"] {
				setWorst("down")
				lat, errPct, rps = 5000, 100.0, 0
				addCause("HTTPRoute detached from prod-gw; TLS listener degraded")
			} else if active["apiserver-down"] || active["scale-zero"] || active["oom-crash"] {
				setWorst("degraded")
				lat, errPct = 420, 48.0
				addCause("Upstream backend returning HTTP 502/503")
			}
		case "coredns":
			lat, rps = 3, 910
			if active["dns-down"] {
				setWorst("down")
				lat, errPct, rps = 3000, 100.0, 0
				addCause("Forwarder loop to 127.0.0.1 causing SERVFAIL/timeout")
			} else if active["apiserver-down"] {
				setWorst("degraded")
				lat, errPct = 180, 12.5
				addCause("Service watch cache stale due to API server outage")
			}
		case "apiserver":
			lat, rps = 8, 650
			if active["apiserver-down"] {
				setWorst("down")
				lat, errPct, rps = 4500, 100.0, 0
				addCause("Static pod flags / etcd TLS endpoint mismatch")
			} else if active["etcd-pvc"] {
				setWorst("degraded")
				lat, errPct = 340, 22.0
				addCause("Persistent storage latency spiking Raft fsync")
			}
		case "etcd":
			lat, rps = 2, 1200
			if active["apiserver-down"] {
				setWorst("down")
				lat, errPct, rps = 5000, 100.0, 0
				addCause("Quorum unreachable on :2379")
			} else if active["etcd-pvc"] {
				setWorst("degraded")
				lat, errPct = 290, 18.0
				addCause("PVC Pending / slow StorageClass binding")
			}
		case "netpol":
			lat, rps = 1, 480
			if active["netpol-block"] {
				setWorst("down")
				lat, errPct, rps = 2000, 100.0, 0
				addCause("Ingress selector blackholing frontend tier TCP traffic")
			} else if active["dns-down"] {
				setWorst("degraded")
				lat, errPct = 120, 14.0
				addCause("Namespace selector resolution delayed by DNS outage")
			}
		case "workload":
			lat, rps = 12, 480
			if active["scale-zero"] {
				setWorst("down")
				lat, errPct, rps = 0, 100.0, 0
				addCause("Deployment scaled to 0/2 ready replicas")
			} else if active["oom-crash"] {
				setWorst("down")
				lat, errPct, rps = 1850, 94.0, 18
				addCause("Container OOMKilled (16Mi limit) in CrashLoopBackOff")
			} else if active["netpol-block"] || active["gateway-down"] {
				setWorst("degraded")
				lat, errPct, rps = 850, 62.0, 60
				addCause("Traffic dropped before reaching healthy pods")
			} else if active["dns-down"] {
				setWorst("degraded")
				lat, errPct = 620, 38.0
				addCause("Upstream DNS lookups timing out")
			}
		case "metrics":
			lat, rps = 5, 160
			if active["metrics-drop"] {
				setWorst("down")
				lat, errPct, rps = 0, 100.0, 0
				addCause("Prometheus scraping /broken-metrics; Alertmanager routed to null-drop")
			} else if active["scale-zero"] || active["oom-crash"] || active["netpol-block"] || active["apiserver-down"] {
				setWorst("degraded")
				lat, errPct = 240, 28.0
				addCause("Target scrape endpoints unreachable or partial")
			}
		}
		if causes == nil {
			causes = []string{}
		}
		return
	}

	makeNode := func(id, label, role string, x, y int, detail, ns, kind, related string, diag []string) topoNode {
		st, lat, errPct, rps, causes := resolveNode(id)
		return topoNode{
			ID: id, Label: label, Role: role, Status: st, X: x, Y: y,
			Detail: detail, Namespace: ns, Kind: kind,
			LatencyMs: lat, ErrorRatePct: errPct, RPS: rps,
			DiagCommands: diag, RootCauses: causes, RelatedLab: related,
		}
	}

	nodes = []topoNode{
		makeNode("gateway", "Gateway / Ingress", "edge", 92, 130, "HTTPRoute / TLS :443", "edge-ingress", "Gateway", "cap02",
			[]string{"kubectl get gateway,httproute -A", "kubectl describe httproute -n edge-ingress"}),
		makeNode("coredns", "CoreDNS", "dns", 272, 46, "kube-dns :53", "kube-system", "Deployment", "cap03",
			[]string{"kubectl get cm coredns -n kube-system -o yaml", "kubectl logs -n kube-system -l k8s-app=kube-dns --tail=30"}),
		makeNode("apiserver", "kube-apiserver", "control", 272, 130, "API :6443", "kube-system", "StaticPod", "cap05",
			[]string{"kubectl get --raw=/readyz?verbose", "kubectl get nodes -o wide"}),
		makeNode("etcd", "etcd / Storage", "storage", 272, 214, "Raft :2379 · PVC", "kube-system", "StatefulStore", "cap07",
			[]string{"kubectl get pvc,pv,storageclass -A", "ETCDCTL_API=3 etcdctl endpoint health"}),
		makeNode("netpol", "NetworkPolicy", "policy", 456, 130, "L3/L4 isolation", "api-tier", "NetworkPolicy", "cap04",
			[]string{"kubectl get networkpolicy -A -o yaml", "kubectl describe netpol -n api-tier"}),
		makeNode("workload", "App Deployment", "app", 636, 130, "replicas: 2/2", "sev1-checkout", "Deployment", "cap01",
			[]string{"kubectl get pods,endpoints -n sev1-checkout", "kubectl describe deploy -n sev1-checkout"}),
		makeNode("metrics", "Observability", "obs", 636, 214, "Prom / Alertmanager", "observability", "Pipeline", "cap19",
			[]string{"kubectl get servicemonitors,pods -n observability", "kubectl top pods -A"}),
	}

	nodeMap := map[string]topoNode{}
	sumLat := 0
	sumErr := 0.0
	for _, n := range nodes {
		nodeMap[n.ID] = n
		sumLat += n.LatencyMs
		sumErr += n.ErrorRatePct
		switch n.Status {
		case "up":
			summary.HealthyNodes++
		case "degraded":
			summary.DegradedNodes++
		default:
			summary.DownNodes++
		}
	}
	summary.TotalNodes = len(nodes)
	if len(nodes) > 0 {
		summary.AvgLatencyMs = sumLat / len(nodes)
		summary.ErrorRatePct = float64(int((sumErr/float64(len(nodes)))*10)) / 10
	}
	summary.ActiveCount = len(active)
	summary.ClusterLive = s.clusterReady()
	summary.IncidentSince = incidentSince

	makeEdge := func(from, to, label string) topoEdge {
		a, b := nodeMap[from], nodeMap[to]
		st := "up"
		loss := 0.0
		if a.Status == "down" || b.Status == "down" {
			st = "down"
			loss = 100.0
		} else if a.Status == "degraded" || b.Status == "degraded" {
			st = "degraded"
			loss = 24.5
		}
		rps := a.RPS
		if b.RPS < rps {
			rps = b.RPS
		}
		return topoEdge{
			From: from, To: to, Label: label, Status: st,
			LatencyMs: (a.LatencyMs + b.LatencyMs) / 2, RPS: rps, PacketLossPct: loss,
		}
	}

	edges = []topoEdge{
		makeEdge("gateway", "apiserver", "route"),
		makeEdge("apiserver", "coredns", "dns"),
		makeEdge("apiserver", "etcd", "raft/tls"),
		makeEdge("apiserver", "netpol", "policy"),
		makeEdge("netpol", "workload", "tcp"),
		makeEdge("workload", "metrics", "scrape"),
	}

	drillDefs := []struct {
		id, title, target, cat, sev, hint, rem, lab string
		blast                                       []string
		mttr                                        int
	}{
		{"dns-down", "CoreDNS Forward Loop", "coredns", "Networking", "SEV-1", "CoreDNS forwards to 127.0.0.1 — all cluster DNS queries time out.", "kubectl edit cm coredns -n kube-system && kubectl rollout restart deploy/coredns -n kube-system", "cap03", []string{"coredns", "netpol", "workload"}, 180},
		{"gateway-down", "Gateway HTTPRoute Detach", "gateway", "Networking", "SEV-1", "External TLS requests return HTTP 503 due to broken parentRef/port.", "kubectl patch httproute -n edge-ingress --type=merge -p '{\"spec\":{\"parentRefs\":[{\"name\":\"prod-gw\"}]}}'", "cap02", []string{"gateway", "workload"}, 180},
		{"netpol-block", "NetworkPolicy Blackhole", "netpol", "Security", "SEV-1", "Ingress selector blocks frontend pods from reaching backend TCP port.", "kubectl describe netpol -n api-tier && kubectl apply -f allow-frontend.yaml", "cap04", []string{"netpol", "workload", "metrics"}, 240},
		{"scale-zero", "Deployment Scaled to 0", "workload", "Workloads", "SEV-2", "Workload replicas dropped to zero causing empty Endpoints.", "kubectl scale deploy -n sev1-checkout --replicas=2", "cap01", []string{"workload", "gateway", "metrics"}, 90},
		{"oom-crash", "OOMKilled CrashLoopBackOff", "workload", "Workloads", "SEV-1", "Container memory limit dropped to 16Mi — restarts climbing rapidly.", "kubectl set resources deploy -n sev1-checkout --limits=memory=256Mi", "cap17", []string{"workload", "gateway", "metrics"}, 180},
		{"apiserver-down", "Control Plane / etcd Loss", "apiserver", "Control Plane", "SEV-1", "Static pod points at dead etcd port — API server unreachable.", "sed -i.bak 's/2399/2379/' /etc/kubernetes/manifests/kube-apiserver.yaml", "cap05", []string{"apiserver", "etcd", "coredns", "workload", "metrics"}, 300},
		{"etcd-pvc", "StorageClass / PVC Pending", "etcd", "Storage", "SEV-2", "VolumeClaimTemplate references missing StorageClass with Delete policy.", "kubectl patch sc fast-nvme -p '{\"volumeBindingMode\":\"WaitForFirstConsumer\"}'", "cap13", []string{"etcd", "apiserver"}, 240},
		{"metrics-drop", "Prometheus Scrape Blindspot", "metrics", "Observability", "SEV-2", "Metrics path drifted to /broken-metrics and critical alerts hit null-drop.", "kubectl apply -f prometheus.yaml -f alertmanager.yaml", "cap19", []string{"metrics"}, 180},
	}
	drills = make([]chaosDrill, 0, len(drillDefs))
	for _, d := range drillDefs {
		drills = append(drills, chaosDrill{
			ID: d.id, Title: d.title, Target: d.target, Category: d.cat,
			Severity: d.sev, Active: active[d.id], Hint: d.hint,
			BlastRadius: d.blast, RemediationCmd: d.rem, RelatedLab: d.lab, MTTRTargetSec: d.mttr,
		})
	}
	return
}

// GET /api/topology
func (s *Server) handleTopology(w http.ResponseWriter, _ *http.Request) {
	nodes, edges, drills, summary, events := s.buildTopologySnapshot()
	activeList := []string{}
	for _, d := range drills {
		if d.Active {
			activeList = append(activeList, d.ID)
		}
	}
	sort.Strings(activeList)
	writeJSON(w, http.StatusOK, map[string]any{
		"nodes":       nodes,
		"edges":       edges,
		"drills":      drills,
		"activeFault": activeList,
		"summary":     summary,
		"events":      events,
	})
}

// POST /api/chaos/inject
func (s *Server) handleChaosInject(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Fault string `json:"fault"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Fault) == "" {
		writeErr(w, http.StatusBadRequest, "fault id required")
		return
	}
	f := strings.TrimSpace(req.Fault)
	if s.clusterReady() {
		if fi, err := os.Stat("deploy/topology/scripts/inject-chaos.sh"); err == nil && !fi.IsDir() {
			go func(fault string) {
				_ = exec.Command("bash", "deploy/topology/scripts/inject-chaos.sh", fault).Run()
			}(f)
		}
	}
	s.chaosMu.Lock()
	if s.activeChaos == nil {
		s.activeChaos = map[string]bool{}
	}
	if len(s.activeChaos) == 0 {
		s.chaosSince = time.Now().UTC().Format(time.RFC3339)
	}
	s.activeChaos[f] = true
	s.appendChaosEventLocked("inject", "error", "Injected fault: "+f+" (blast cascade active)")
	s.chaosMu.Unlock()
	s.handleTopology(w, r)
}

// POST /api/chaos/heal
func (s *Server) handleChaosHeal(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Fault string `json:"fault"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	if s.clusterReady() {
		if fi, err := os.Stat("deploy/topology/scripts/heal-chaos.sh"); err == nil && !fi.IsDir() {
			target := req.Fault
			if target == "" {
				target = "all"
			}
			go func(t string) {
				_ = exec.Command("bash", "deploy/topology/scripts/heal-chaos.sh", t).Run()
			}(target)
		}
	}
	s.chaosMu.Lock()
	if req.Fault == "" || req.Fault == "all" {
		if s.chaosSince != "" {
			if t0, err := time.Parse(time.RFC3339, s.chaosSince); err == nil {
				mttr := int(time.Since(t0).Seconds())
				s.appendChaosEventLocked("mttr", "ok", "All faults healed — MTTR: "+strconvItoa(mttr)+"s")
			}
		} else {
			s.appendChaosEventLocked("heal", "ok", "Cluster healed — all nodes nominal")
		}
		s.activeChaos = map[string]bool{}
		s.chaosSince = ""
	} else {
		delete(s.activeChaos, req.Fault)
		s.appendChaosEventLocked("heal", "ok", "Healed fault: "+req.Fault)
		if len(s.activeChaos) == 0 {
			s.chaosSince = ""
		}
	}
	s.chaosMu.Unlock()
	s.handleTopology(w, r)
}

// POST /api/chaos/preset  (random | storm)
func (s *Server) handleChaosPreset(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Preset string `json:"preset"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	pool := []string{"dns-down", "gateway-down", "netpol-block", "scale-zero", "oom-crash", "apiserver-down", "etcd-pvc", "metrics-drop"}

	s.chaosMu.Lock()
	if s.activeChaos == nil {
		s.activeChaos = map[string]bool{}
	}
	if len(s.activeChaos) == 0 {
		s.chaosSince = time.Now().UTC().Format(time.RFC3339)
	}
	switch req.Preset {
	case "storm":
		for _, f := range []string{"dns-down", "gateway-down", "metrics-drop"} {
			s.activeChaos[f] = true
		}
		s.appendChaosEventLocked("preset", "error", "SEV-1 Cascade Storm triggered (dns-down, gateway-down, metrics-drop)")
	default:
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(pool))))
		pick := pool[n.Int64()]
		s.activeChaos[pick] = true
		s.appendChaosEventLocked("preset", "warn", "Random blind-triage fault injected: "+pick)
	}
	s.chaosMu.Unlock()
	s.handleTopology(w, r)
}

// POST /api/chaos/probe — synthetic hop-by-hop request trace
func (s *Server) handleChaosProbe(w http.ResponseWriter, _ *http.Request) {
	nodes, _, _, _, _ := s.buildTopologySnapshot()
	byID := map[string]topoNode{}
	for _, n := range nodes {
		byID[n.ID] = n
	}
	order := []string{"gateway", "apiserver", "coredns", "netpol", "workload", "metrics"}
	hops := make([]probeHop, 0, len(order))
	failed := false
	failReason := ""
	totalMs := 0
	code := 200
	for _, id := range order {
		n := byID[id]
		if failed {
			hops = append(hops, probeHop{Node: id, Label: n.Label, Status: "skipped", LatencyMs: 0, Detail: "Skipped due to upstream failure"})
			continue
		}
		totalMs += n.LatencyMs
		switch n.Status {
		case "down":
			failed = true
			failReason = n.Label + " failed"
			code = 503
			if id == "dns" || id == "coredns" {
				code = 504
			}
			msg := "Connection refused / timeout"
			if len(n.RootCauses) > 0 {
				msg = n.RootCauses[0]
			}
			hops = append(hops, probeHop{Node: id, Label: n.Label, Status: "failed", LatencyMs: n.LatencyMs, Detail: msg})
		case "degraded":
			hops = append(hops, probeHop{Node: id, Label: n.Label, Status: "slow", LatencyMs: n.LatencyMs, Detail: "High latency / partial error rate"})
		default:
			hops = append(hops, probeHop{Node: id, Label: n.Label, Status: "ok", LatencyMs: n.LatencyMs, Detail: "Healthy response"})
		}
	}
	summary := "HTTP 200 OK — end-to-end request succeeded"
	sev := "ok"
	if failed {
		summary = "HTTP " + strconvItoa(code) + " — request halted at " + failReason
		sev = "error"
	}
	s.chaosMu.Lock()
	s.appendChaosEventLocked("probe", sev, summary+" ("+strconvItoa(totalMs)+"ms)")
	s.chaosMu.Unlock()

	writeJSON(w, http.StatusOK, probeResult{
		OK: !failed, HTTPCode: code, TotalMs: totalMs,
		Summary: summary, CheckedAt: time.Now().UTC().Format("15:04:05"), Hops: hops,
	})
}

func strconvItoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

// stageLocalCapstoneFiles runs setup.sh with /opt/course remapped into s.diff.RootDir()
// so file-based Capstone SEV-1 labs work seamlessly locally without Docker or root.
func (s *Server) stageLocalCapstoneFiles(b *bank.Bank, qids []string, params map[string]map[string]string) {
	if b.ID != "capstone-incidents" {
		return
	}
	root := s.diff.RootDir()
	for _, qid := range qids {
		raw, err := os.ReadFile(b.RuntimePath(qid, "setup.sh"))
		if err != nil {
			continue
		}
		rendered, err := bank.RenderText(string(raw), params[qid])
		if err != nil {
			continue
		}
		lines := strings.Split(strings.ReplaceAll(rendered, "\r\n", "\n"), "\n")
		for i := 0; i < len(lines); i++ {
			ln := strings.TrimSpace(lines[i])
			if !strings.HasPrefix(ln, "cat <<") || !strings.Contains(ln, ">") {
				continue
			}
			// Parse `cat <<'TAG' > /opt/course/...`
			left, right, ok := strings.Cut(ln, ">")
			if !ok {
				continue
			}
			tagPart := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(left), "cat <<"))
			tagPart = strings.TrimLeft(tagPart, "-")
			tag := strings.Trim(strings.TrimSpace(tagPart), "'\"")
			target := strings.Trim(strings.TrimSpace(right), "'\"")
			var buf []string
			for i++; i < len(lines) && lines[i] != tag; i++ {
				buf = append(buf, lines[i])
			}
			if strings.HasPrefix(target, "/opt/course/") && root != "/opt/course" {
				target = filepath.Join(root, strings.TrimPrefix(target, "/opt/course/"))
			}
			if err := s.diff.WriteFile(target, strings.Join(buf, "\n")+"\n"); err != nil {
				continue
			}
		}
	}
}

// Suppress unused import lint when bank package evolves.
var _ = bank.TypeHandsOn
