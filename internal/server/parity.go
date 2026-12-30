package server

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"kube-forge/internal/bank"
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

// GET /api/system/diff-summary
func (s *Server) handleSystemDiffSummary(w http.ResponseWriter, _ *http.Request) {
	files := s.diff.ChangedFiles()
	all, _ := s.diff.ListFiles()
	writeJSON(w, http.StatusOK, map[string]any{
		"rootDir": s.diff.RootDir(),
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

type topoNode struct {
	ID     string `json:"id"`
	Label  string `json:"label"`
	Role   string `json:"role"`
	Status string `json:"status"` // up | down
	X      int    `json:"x"`
	Y      int    `json:"y"`
	Detail string `json:"detail"`
}

type topoEdge struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Label  string `json:"label"`
	Status string `json:"status"` // up | down
}

type chaosDrill struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Target string `json:"target"`
	Active bool   `json:"active"`
	Hint   string `json:"hint"`
}

func (s *Server) buildTopologySnapshot() (nodes []topoNode, edges []topoEdge, drills []chaosDrill) {
	s.chaosMu.RLock()
	active := make(map[string]bool, len(s.activeChaos))
	for k, v := range s.activeChaos {
		active[k] = v
	}
	s.chaosMu.RUnlock()

	st := func(faults ...string) string {
		for _, f := range faults {
			if active[f] {
				return "down"
			}
		}
		return "up"
	}

	clusterUp := s.clusterReady()
	nodes = []topoNode{
		{ID: "gateway", Label: "Gateway / Ingress", Role: "edge", Status: st("gateway-down"), X: 80, Y: 120, Detail: "HTTPRoute / TLS :443"},
		{ID: "coredns", Label: "CoreDNS", Role: "dns", Status: st("dns-down"), X: 250, Y: 45, Detail: "kube-dns :53"},
		{ID: "apiserver", Label: "kube-apiserver", Role: "control", Status: func() string {
			if active["apiserver-down"] {
				return "down"
			}
			if clusterUp {
				return "up"
			}
			return "up" // simulated healthy graph when running local sandbox without k3s
		}(), X: 250, Y: 120, Detail: "API :6443"},
		{ID: "netpol", Label: "NetworkPolicy", Role: "policy", Status: st("netpol-block"), X: 430, Y: 120, Detail: "L3/L4 isolation"},
		{ID: "workload", Label: "App Deployment", Role: "app", Status: st("scale-zero", "netpol-block"), X: 600, Y: 120, Detail: "replicas: 2"},
		{ID: "etcd", Label: "etcd / State", Role: "storage", Status: st("apiserver-down"), X: 250, Y: 195, Detail: "Raft :2379"},
		{ID: "metrics", Label: "Observability", Role: "obs", Status: st("metrics-drop"), X: 600, Y: 195, Detail: "Prom / Alerts"},
	}

	edgeSt := func(from, to string) string {
		for _, n := range nodes {
			if (n.ID == from || n.ID == to) && n.Status == "down" {
				return "down"
			}
		}
		return "up"
	}
	edges = []topoEdge{
		{From: "gateway", To: "apiserver", Label: "route", Status: edgeSt("gateway", "apiserver")},
		{From: "apiserver", To: "coredns", Label: "dns", Status: edgeSt("apiserver", "coredns")},
		{From: "apiserver", To: "etcd", Label: "tls", Status: edgeSt("apiserver", "etcd")},
		{From: "apiserver", To: "netpol", Label: "policy", Status: edgeSt("apiserver", "netpol")},
		{From: "netpol", To: "workload", Label: "tcp", Status: edgeSt("netpol", "workload")},
		{From: "workload", To: "metrics", Label: "scrape", Status: edgeSt("workload", "metrics")},
	}

	drillDefs := []struct{ id, title, target, hint string }{
		{"dns-down", "Break CoreDNS Loop", "coredns", "CoreDNS forwards to loopback — pods cannot resolve cluster services."},
		{"gateway-down", "Break Gateway HTTPRoute", "gateway", "External edge traffic returns HTTP 503 due to detached parentRef."},
		{"netpol-block", "Blackhole NetworkPolicy", "netpol", "Ingress selector blocks traffic from frontend pods to workload tier."},
		{"scale-zero", "Scale Workload to 0", "workload", "Deployment replicas dropped to zero causing empty Endpoints."},
		{"apiserver-down", "Degrade Control Plane", "apiserver", "Simulated apiserver / etcd flag mismatch outage."},
		{"metrics-drop", "Drop Metrics Pipeline", "metrics", "Prometheus scrape path broken — alerts silenced."},
	}
	drills = make([]chaosDrill, 0, len(drillDefs))
	for _, d := range drillDefs {
		drills = append(drills, chaosDrill{ID: d.id, Title: d.title, Target: d.target, Active: active[d.id], Hint: d.hint})
	}
	return
}

// GET /api/topology
func (s *Server) handleTopology(w http.ResponseWriter, _ *http.Request) {
	nodes, edges, drills := s.buildTopologySnapshot()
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
	s.chaosMu.Lock()
	if s.activeChaos == nil {
		s.activeChaos = map[string]bool{}
	}
	s.activeChaos[strings.TrimSpace(req.Fault)] = true
	s.chaosMu.Unlock()
	s.handleTopology(w, r)
}

// POST /api/chaos/heal
func (s *Server) handleChaosHeal(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Fault string `json:"fault"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	s.chaosMu.Lock()
	if req.Fault == "" || req.Fault == "all" {
		s.activeChaos = map[string]bool{}
	} else {
		delete(s.activeChaos, req.Fault)
	}
	s.chaosMu.Unlock()
	s.handleTopology(w, r)
}

// Suppress unused import lint when bank package evolves.
var _ = bank.TypeHandsOn
