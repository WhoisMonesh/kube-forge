package server

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"kube-forge/internal/bank"
	"kube-forge/internal/diff"
	"kube-forge/internal/docsproxy"
	"kube-forge/internal/draw"
	"kube-forge/internal/grader"
	"kube-forge/internal/history"
	"kube-forge/internal/session"
	"kube-forge/internal/terminal"
	"kube-forge/internal/updater"
)

type Config struct {
	BanksDir     string
	StateDir     string
	StaticDir    string
	StaticFS     fs.FS
	Kubeconfig   string
	DesktopAddr  string
	OpenerAddr   string
	ProxyAddr    string
	ShellCmd     []string
	GradeWorkers int
	Profile      string // lite | full | lite+desktop
}

type Server struct {
	mu          sync.RWMutex
	cfg         Config
	startedAt   time.Time
	banks       map[string]*bank.Bank
	order       []string
	sessions    *session.Manager
	history     *history.Store
	updater     *updater.Manager
	diff        *diff.Manager
	chaosMu       sync.RWMutex
	activeChaos   map[string]bool
	chaosSince    string
	chaosEvents   []chaosEvent
	upgradeMu       sync.RWMutex
	activeContext   string
	warRooms        map[string]*warRoom
	labMu           sync.Mutex
	activeSeededQID string
	savedQResults   map[string]grader.QuestionResult
	mux             *http.ServeMux
}

func New(cfg Config) (*Server, error) {
	if cfg.StateDir == "" {
		cfg.StateDir = ".data"
	}
	if cfg.GradeWorkers <= 0 {
		cfg.GradeWorkers = 4
	}
	if cfg.Profile == "" {
		cfg.Profile = "lite"
	}
	list, err := bank.LoadCatalog(cfg.BanksDir)
	if err != nil {
		return nil, err
	}
	sm, err := session.NewManager(filepath.Join(cfg.StateDir, "session.json"), time.Now)
	if err != nil {
		return nil, err
	}
	hs, err := history.Open(filepath.Join(cfg.StateDir, "history.json"))
	if err != nil {
		return nil, err
	}
	labRoot := resolveLabRoot(cfg.StateDir)
	if labRoot != "/opt/course" && os.Getenv("KF_LAB_ROOT") == "" {
		_ = os.Setenv("KF_LAB_ROOT", labRoot)
	}
	s := &Server{
		cfg:         cfg,
		startedAt:   time.Now(),
		banks:       map[string]*bank.Bank{},
		sessions:    sm,
		history:     hs,
		diff:          diff.New(labRoot),
		activeChaos:   map[string]bool{},
		savedQResults: map[string]grader.QuestionResult{},
		mux:           http.NewServeMux(),
	}
	for _, b := range list {
		s.banks[b.ID] = b
		s.order = append(s.order, b.ID)
	}
	s.updater = updater.New(updater.Options{
		Profile:       cfg.Profile,
		Disabled:      os.Getenv("KF_UPDATE_DISABLED") == "1",
		OnReloadBanks: s.ReloadBanks,
	})
	s.routes()
	return s, nil
}

// ReloadBanks hot-reloads all question banks from disk without restarting kf-server.
func (s *Server) ReloadBanks() (int, int, error) {
	list, err := bank.LoadCatalog(s.cfg.BanksDir)
	if err != nil {
		return 0, 0, err
	}
	nb := make(map[string]*bank.Bank, len(list))
	order := make([]string, 0, len(list))
	totalQ := 0
	for _, b := range list {
		nb[b.ID] = b
		order = append(order, b.ID)
		totalQ += len(b.Questions)
	}
	s.mu.Lock()
	s.banks = nb
	s.order = order
	s.mu.Unlock()
	return len(list), totalQ, nil
}

// Handler wraps all routes with a cross-site origin guard on mutating requests.
func (s *Server) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isMutating(r.Method) && crossSite(r) {
			writeErr(w, http.StatusForbidden, "cross-origin state-changing request refused")
			return
		}
		s.mux.ServeHTTP(w, r)
	})
}

func isMutating(method string) bool {
	return method != http.MethodGet && method != http.MethodHead && method != http.MethodOptions
}

func crossSite(r *http.Request) bool {
	if sfs := r.Header.Get("Sec-Fetch-Site"); sfs != "" && sfs != "same-origin" && sfs != "none" {
		return true
	}
	if orig := r.Header.Get("Origin"); orig != "" {
		u, err := url.Parse(orig)
		if err != nil || !strings.EqualFold(u.Host, r.Host) {
			return true
		}
	}
	return false
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("ok"))
	})
	s.mux.HandleFunc("GET /api/ready", s.handleReady)
	s.mux.HandleFunc("GET /api/info", s.handleInfo)
	s.mux.HandleFunc("GET /api/system", s.handleSystem)
	s.mux.HandleFunc("GET /api/banks", s.handleBanks)
	s.mux.HandleFunc("GET /api/banks/{id}", s.handleBankDetail)
	s.mux.HandleFunc("GET /api/session", s.handleGetSession)
	s.mux.HandleFunc("POST /api/session/start", s.handleStart)
	s.mux.HandleFunc("POST /api/session/end", s.handleEnd)
	s.mux.HandleFunc("DELETE /api/session", s.handleReset)
	s.mux.HandleFunc("PUT /api/session/focus", s.handleFocus)
	s.mux.HandleFunc("GET /api/questions/{id}", s.handleQuestion)
	s.mux.HandleFunc("GET /api/questions/{id}/hints/{n}", s.handleHint)
	s.mux.HandleFunc("GET /api/questions/{id}/solution", s.handleSolution)
	s.mux.HandleFunc("PUT /api/questions/{id}/answer", s.handleAnswer)
	s.mux.HandleFunc("POST /api/questions/{id}/check", s.handleCheckOne)
	s.mux.HandleFunc("POST /api/questions/check-all", s.handleCheckAll)
	s.mux.HandleFunc("POST /api/questions/{id}/reset", s.handleResetOne)
	s.mux.HandleFunc("GET /api/results", s.handleResults)
	s.mux.HandleFunc("GET /api/analytics", s.handleAnalytics)
	s.mux.HandleFunc("GET /api/history", s.handleHistory)
	s.mux.HandleFunc("GET /api/history/export", s.handleHistoryExport)
	s.mux.HandleFunc("POST /api/history/import", s.handleHistoryImport)
	s.mux.HandleFunc("DELETE /api/history", s.handleHistoryClear)
	s.mux.Handle("GET /api/terminal", terminal.Handler(s.cfg.ShellCmd, s.cfg.Kubeconfig, func() bool {
		return s.sessions.Snapshot().Status == session.StateRunning
	}))
	if s.cfg.DesktopAddr != "" {
		s.mux.Handle("/desktop", newDesktopProxy(s.cfg.DesktopAddr, func() bool {
			return s.sessions.Snapshot().Status == session.StateRunning
		}))
		s.mux.Handle("/desktop/", newDesktopProxy(s.cfg.DesktopAddr, func() bool {
			return s.sessions.Snapshot().Status == session.StateRunning
		}))
	}
	s.mux.HandleFunc("POST /api/lab/seed", s.handleSeedLab)
	s.mux.HandleFunc("POST /api/lab/reset", s.handleResetLab)
	s.mux.HandleFunc("GET /api/lab/health", s.handleLabHealth)
	s.mux.HandleFunc("GET /api/lab/overview", s.handleLabOverview)
	s.mux.HandleFunc("GET /api/lab/nodes", s.handleLabNodes)
	s.mux.HandleFunc("GET /api/lab/pod-logs", s.handlePodLogs)
	s.mux.HandleFunc("GET /api/lab/proxy-stats", s.handleProxyStats)
	s.mux.HandleFunc("POST /api/docs/open", s.handleDocsOpen)
	s.mux.HandleFunc("GET /api/update/status", s.handleUpdateStatus)
	s.mux.HandleFunc("POST /api/update/apply", s.handleUpdateApply)
	s.mux.HandleFunc("POST /api/update/reload-banks", s.handleUpdateReloadBanks)
	s.mux.HandleFunc("POST /api/update/dismiss", s.handleUpdateDismiss)
	s.mux.HandleFunc("GET /api/system/file", s.handleSystemFileGet)
	s.mux.HandleFunc("PUT /api/system/file", s.handleSystemFilePut)
	s.mux.HandleFunc("GET /api/system/file/diff", s.handleSystemFileDiff)
	s.mux.HandleFunc("GET /api/system/diff-summary", s.handleSystemDiffSummary)
	s.mux.HandleFunc("GET /api/srs/due", s.handleSRSDue)
	s.mux.HandleFunc("GET /api/roadmaps", s.handleRoadmaps)
	s.mux.HandleFunc("GET /api/topology", s.handleTopology)
	s.mux.HandleFunc("POST /api/chaos/inject", s.handleChaosInject)
	s.mux.HandleFunc("POST /api/chaos/heal", s.handleChaosHeal)
	s.mux.HandleFunc("POST /api/chaos/preset", s.handleChaosPreset)
	s.mux.HandleFunc("POST /api/chaos/probe", s.handleChaosProbe)
	s.mux.HandleFunc("GET /api/clusters/contexts", s.handleClusterContexts)
	s.mux.HandleFunc("POST /api/clusters/use-context", s.handleUseContext)
	s.mux.HandleFunc("GET /api/lab/events/stream", s.handleEventsStream)
	s.mux.HandleFunc("GET /api/security/events", s.handleSecurityEvents)
	s.mux.HandleFunc("GET /api/sprints", s.handleSprints)
	s.mux.HandleFunc("POST /api/sprints/start", s.handleSprintStart)
	s.mux.HandleFunc("GET /api/snapshots", s.handleSnapshotsList)
	s.mux.HandleFunc("POST /api/snapshots/save", s.handleSnapshotSave)
	s.mux.HandleFunc("POST /api/snapshots/restore", s.handleSnapshotRestore)
	s.mux.HandleFunc("DELETE /api/snapshots/{id}", s.handleSnapshotDelete)
	s.mux.HandleFunc("GET /api/explain/{resource}", s.handleExplain)
	s.mux.HandleFunc("POST /api/banks/import-pack", s.handleBankImportPack)
	s.mux.HandleFunc("GET /api/srs/export", s.handleSRSExport)
	s.mux.HandleFunc("GET /api/issues/status", s.handleIssuesStatus)
	s.mux.HandleFunc("POST /api/issues/report", s.handleIssuesReport)
	s.mux.HandleFunc("POST /api/warroom/create", s.handleWarRoomCreate)
	s.mux.HandleFunc("GET /api/warroom/{code}", s.handleWarRoomGet)
	s.mux.HandleFunc("POST /api/warroom/{code}/submit", s.handleWarRoomSubmit)
	s.mux.HandleFunc("/", s.handleStatic)
}

func (s *Server) handleReady(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	bankCount := len(s.banks)
	totalQ := 0
	for _, b := range s.banks {
		totalQ += len(b.Questions)
	}
	s.mu.RUnlock()
	writeJSON(w, http.StatusOK, map[string]any{
		"ready":          bankCount > 0,
		"bankCount":      bankCount,
		"totalQuestions": totalQ,
		"clusterReady":   s.clusterReady(),
		"uptimeSeconds":  int(time.Since(s.startedAt).Seconds()),
	})
}

func isValidK8sName(name string) bool {
	if len(name) == 0 || len(name) > 253 {
		return false
	}
	for _, r := range name {
		if !((r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '.') {
			return false
		}
	}
	return true
}

func (s *Server) handleLabNodes(w http.ResponseWriter, r *http.Request) {
	type nodeInfo struct {
		Name        string `json:"name"`
		Status      string `json:"status"`
		Version     string `json:"version"`
		Arch        string `json:"arch"`
		CPU         string `json:"cpu"`
		Memory      string `json:"memory"`
	}
	if !s.clusterReady() {
		writeJSON(w, http.StatusOK, map[string]any{"ready": false, "nodes": []nodeInfo{}})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "kubectl", "--kubeconfig", s.cfg.Kubeconfig, "get", "nodes", "-o", "json").Output()
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"ready": false, "nodes": []nodeInfo{}})
		return
	}
	var doc struct {
		Items []struct {
			Metadata struct {
				Name string `json:"name"`
			} `json:"metadata"`
			Status struct {
				NodeInfo struct {
					KubeletVersion string `json:"kubeletVersion"`
					Architecture   string `json:"architecture"`
				} `json:"nodeInfo"`
				Allocatable map[string]string `json:"allocatable"`
				Conditions  []struct {
					Type   string `json:"type"`
					Status string `json:"status"`
				} `json:"conditions"`
			} `json:"status"`
		} `json:"items"`
	}
	nodes := []nodeInfo{}
	if json.Unmarshal(out, &doc) == nil {
		for _, it := range doc.Items {
			st := "NotReady"
			for _, c := range it.Status.Conditions {
				if c.Type == "Ready" && c.Status == "True" {
					st = "Ready"
				}
			}
			nodes = append(nodes, nodeInfo{
				Name:    it.Metadata.Name,
				Status:  st,
				Version: it.Status.NodeInfo.KubeletVersion,
				Arch:    it.Status.NodeInfo.Architecture,
				CPU:     it.Status.Allocatable["cpu"],
				Memory:  it.Status.Allocatable["memory"],
			})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"ready": true, "nodes": nodes})
}

func (s *Server) handlePodLogs(w http.ResponseWriter, r *http.Request) {
	ns := strings.TrimSpace(r.URL.Query().Get("ns"))
	pod := strings.TrimSpace(r.URL.Query().Get("pod"))
	if !isValidK8sName(ns) || !isValidK8sName(pod) {
		writeErr(w, http.StatusBadRequest, "invalid namespace or pod name")
		return
	}
	skipNS := map[string]bool{"kube-system": true, "kube-public": true, "kube-node-lease": true}
	if skipNS[ns] {
		writeErr(w, http.StatusForbidden, "system namespace logs are restricted in lab view")
		return
	}
	tail := 80
	if tRaw := r.URL.Query().Get("tail"); tRaw != "" {
		if n, err := strconv.Atoi(tRaw); err == nil && n > 0 && n <= 300 {
			tail = n
		}
	}
	if !s.clusterReady() {
		writeErr(w, http.StatusServiceUnavailable, "cluster is not reachable")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "kubectl", "--kubeconfig", s.cfg.Kubeconfig, "logs", "-n", ns, pod, "--tail="+strconv.Itoa(tail))
	out, err := cmd.CombinedOutput()
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"ns": ns, "pod": pod, "logs": strings.TrimSpace(string(out)), "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ns": ns, "pod": pod, "logs": string(out)})
}

func (s *Server) handleCheckAll(w http.ResponseWriter, r *http.Request) {
	snap := s.sessions.Snapshot()
	if snap.Status != session.StateRunning || !session.GradesPerTask(snap.Mode) {
		writeErr(w, http.StatusForbidden, "check-all is only available in training mode")
		return
	}
	b, _ := s.getBank(snap.BankID)
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	res := grader.Grade(ctx, b, snap.QuestionIDs, grader.Options{
		Workers: s.cfg.GradeWorkers,
		Runner:  grader.LocalRunner{Kubeconfig: s.cfg.Kubeconfig},
		Params:  snap.Params,
		Answers: snap.Answers,
		Mode:    snap.Mode,
		Seed:    snap.Seed,
	})
	res = s.mergeSavedResults(b, res)
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleInfo(w http.ResponseWriter, _ *http.Request) {
	us := s.updater.Snapshot()
	writeJSON(w, http.StatusOK, map[string]any{
		"name":            "kube-forge",
		"version":         us.CurrentVersion,
		"commit":          us.CurrentCommit,
		"channel":         us.Channel,
		"profile":         s.cfg.Profile,
		"gradeWorkers":    s.cfg.GradeWorkers,
		"desktopEnabled":  s.cfg.DesktopAddr != "",
		"proxyAddr":       s.cfg.ProxyAddr,
		"clusterReady":    s.clusterReady(),
		"updateAvailable": us.UpdateAvailable,
		"features": []string{
			"k3s-lite-mode",
			"xfce-novnc-desktop",
			"firefox-docs-browser",
			"xterm-pty-terminal",
			"parameterized-questions",
			"parallel-declarative-grader",
			"answer-key-separation",
			"adaptive-weak-domain-draw",
			"gateway-api",
			"cks-security-labs",
			"docs-proxy-deny-overrides",
			"ota-direct-update",
		},
	})
}

func (s *Server) clusterReady() bool {
	if s.cfg.Kubeconfig == "" {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "kubectl", "--kubeconfig", s.cfg.Kubeconfig, "get", "--raw", "/readyz")
	return cmd.Run() == nil
}

type seedResult struct {
	ID     string `json:"id"`
	OK     bool   `json:"ok"`
	Output string `json:"output,omitempty"`
}

// wipeLabNamespaces deletes all non-system namespaces and leftover cluster-scoped lab objects
// (PVs, custom StorageClasses, non-system PriorityClasses) so ONLY the active lab exists in k3s.
func (s *Server) wipeLabNamespaces(ctx context.Context) {
	if !s.clusterReady() {
		return
	}
	wctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	out, err := exec.CommandContext(wctx, "kubectl", "--kubeconfig", s.cfg.Kubeconfig,
		"get", "ns", "-o", "jsonpath={.items[*].metadata.name}").Output()
	if err == nil {
		keep := map[string]bool{
			"default": true, "kube-system": true, "kube-public": true, "kube-node-lease": true,
		}
		var toDelete []string
		for _, ns := range strings.Fields(string(out)) {
			if !keep[ns] {
				toDelete = append(toDelete, ns)
			}
		}
		if len(toDelete) > 0 {
			// Mark namespaces Terminating first so controllers cannot recreate pods,
			// then force-delete pods immediately to skip the 30s graceful termination period.
			args := append([]string{"--kubeconfig", s.cfg.Kubeconfig, "delete", "ns", "--ignore-not-found", "--wait=false"}, toDelete...)
			_ = exec.CommandContext(wctx, "kubectl", args...).Run()
			var wg sync.WaitGroup
			for _, ns := range toDelete {
				wg.Add(1)
				go func(ns string) {
					defer wg.Done()
					_ = exec.CommandContext(wctx, "kubectl", "--kubeconfig", s.cfg.Kubeconfig,
						"delete", "pods", "--all", "--grace-period=0", "--force", "--ignore-not-found", "-n", ns).Run()
				}(ns)
			}
			wg.Wait()
			waitArgs := append([]string{"--kubeconfig", s.cfg.Kubeconfig, "wait", "--for=delete", "--timeout=15s"}, func() []string {
				r := make([]string, len(toDelete))
				for i, ns := range toDelete {
					r[i] = "ns/" + ns
				}
				return r
			}()...)
			_ = exec.CommandContext(wctx, "kubectl", waitArgs...).Run()
		}
	}
	// Clean leftover cluster-scoped lab resources while keeping k3s built-ins intact.
	if pvOut, err := exec.CommandContext(wctx, "kubectl", "--kubeconfig", s.cfg.Kubeconfig,
		"get", "pv", "-o", "jsonpath={.items[*].metadata.name}").Output(); err == nil {
		if pvs := strings.Fields(string(pvOut)); len(pvs) > 0 {
			args := append([]string{"--kubeconfig", s.cfg.Kubeconfig, "delete", "pv", "--ignore-not-found", "--timeout=10s"}, pvs...)
			_ = exec.CommandContext(wctx, "kubectl", args...).Run()
		}
	}
	if scOut, err := exec.CommandContext(wctx, "kubectl", "--kubeconfig", s.cfg.Kubeconfig,
		"get", "storageclass", "-o", "jsonpath={.items[*].metadata.name}").Output(); err == nil {
		var delSC []string
		for _, sc := range strings.Fields(string(scOut)) {
			if sc != "local-path" {
				delSC = append(delSC, sc)
			}
		}
		if len(delSC) > 0 {
			args := append([]string{"--kubeconfig", s.cfg.Kubeconfig, "delete", "storageclass", "--ignore-not-found"}, delSC...)
			_ = exec.CommandContext(wctx, "kubectl", args...).Run()
		}
	}
	if pcOut, err := exec.CommandContext(wctx, "kubectl", "--kubeconfig", s.cfg.Kubeconfig,
		"get", "priorityclass", "-o", "jsonpath={.items[*].metadata.name}").Output(); err == nil {
		var delPC []string
		for _, pc := range strings.Fields(string(pcOut)) {
			if !strings.HasPrefix(pc, "system-") {
				delPC = append(delPC, pc)
			}
		}
		if len(delPC) > 0 {
			args := append([]string{"--kubeconfig", s.cfg.Kubeconfig, "delete", "priorityclass", "--ignore-not-found"}, delPC...)
			_ = exec.CommandContext(wctx, "kubectl", args...).Run()
		}
	}
}

func (s *Server) activeQuestionID(snap session.State) string {
	s.labMu.Lock()
	active := s.activeSeededQID
	s.labMu.Unlock()
	if active != "" && slices.Contains(snap.QuestionIDs, active) {
		return active
	}
	if len(snap.QuestionIDs) > 0 {
		return snap.QuestionIDs[0]
	}
	return ""
}

func (s *Server) mergeSavedResults(b *bank.Bank, res *grader.Results) *grader.Results {
	if res == nil || b == nil || b.ExamType != bank.TypeHandsOn || b.ID == "capstone-incidents" {
		return res
	}
	s.labMu.Lock()
	active := s.activeSeededQID
	saved := make(map[string]grader.QuestionResult, len(s.savedQResults))
	for k, v := range s.savedQResults {
		saved[k] = v
	}
	s.labMu.Unlock()
	if len(saved) == 0 {
		return res
	}
	domMap := map[string]grader.DomainResult{}
	for _, d := range res.Domains {
		d.Earned = 0
		d.Total = 0
		d.QuestionCount = 0
		domMap[d.Domain] = d
	}
	earned, total := 0, 0
	for i := range res.Questions {
		qid := res.Questions[i].ID
		if qid != active {
			if prev, ok := saved[qid]; ok {
				res.Questions[i] = prev
			}
		}
		q := res.Questions[i]
		earned += q.Earned
		total += q.Total
		d := domMap[q.Domain]
		d.Domain = q.Domain
		d.Earned += q.Earned
		d.Total += q.Total
		d.QuestionCount++
		domMap[q.Domain] = d
	}
	var wSum, wScore float64
	for i := range res.Domains {
		d := domMap[res.Domains[i].Domain]
		res.Domains[i] = d
		if d.Total > 0 {
			wt := float64(d.WeightPct)
			if wt <= 0 {
				wt = 1
			}
			wSum += wt
			wScore += wt * (float64(d.Earned) / float64(d.Total))
		}
	}
	res.Earned = earned
	res.Total = total
	if total > 0 {
		res.PointsPercent = (earned * 100) / total
	}
	if wSum > 0 {
		res.Percent = int(wScore*100/wSum + 0.5)
	}
	res.Passed = res.Percent >= res.PassingScore
	return res
}

func (s *Server) runSeedAll(ctx context.Context, b *bank.Bank, qids []string, params map[string]map[string]string) []seedResult {
	var out []seedResult
	for _, qid := range qids {
		p := b.RuntimePath(qid, "setup.sh")
		raw, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		rendered, err := bank.RenderText(string(raw), params[qid])
		if err != nil {
			out = append(out, seedResult{ID: qid, OK: false, Output: err.Error()})
			continue
		}
		cctx, cancel := context.WithTimeout(ctx, 30*time.Second)
		cmd := exec.CommandContext(cctx, "bash", "-c", rendered)
		env := os.Environ()
		if s.cfg.Kubeconfig != "" {
			env = append(env, "KUBECONFIG="+s.cfg.Kubeconfig)
		}
		cmd.Env = env
		bOut, runErr := cmd.CombinedOutput()
		cancel()
		out = append(out, seedResult{ID: qid, OK: runErr == nil, Output: strings.TrimSpace(string(bOut))})
	}
	// Ensure files created by setup.sh are writable by the non-root `candidate` user (UID 1000) in kf-desktop.
	_ = exec.CommandContext(ctx, "sh", "-c", "chown -R 1000:1000 /opt/course /opt/backup 2>/dev/null || true").Run()
	return out
}

// handleSeedLab seeds ONLY the active focused lab into k3s (pass ?all=1 to seed every drawn task).
func (s *Server) handleSeedLab(w http.ResponseWriter, r *http.Request) {
	snap := s.sessions.Snapshot()
	if snap.Status != session.StateRunning {
		writeErr(w, http.StatusConflict, "start a hands-on session first")
		return
	}
	b, ok := s.getBank(snap.BankID)
	if !ok || b.ExamType != bank.TypeHandsOn {
		writeErr(w, http.StatusBadRequest, "seeding applies to hands-on banks only")
		return
	}
	qids := snap.QuestionIDs
	if r.URL.Query().Get("all") != "1" {
		if aq := s.activeQuestionID(snap); aq != "" {
			qids = []string{aq}
			s.labMu.Lock()
			s.wipeLabNamespaces(r.Context())
			s.activeSeededQID = aq
			seeded := s.runSeedAll(r.Context(), b, qids, snap.Params)
			s.labMu.Unlock()
			writeJSON(w, http.StatusOK, map[string]any{"seeded": seeded})
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"seeded": s.runSeedAll(r.Context(), b, qids, snap.Params)})
}

// handleResetLab wipes all non-system namespaces + /opt/course/kf-* and re-seeds ONLY the active lab cleanly.
func (s *Server) handleResetLab(w http.ResponseWriter, r *http.Request) {
	snap := s.sessions.Snapshot()
	if snap.Status != session.StateRunning {
		writeErr(w, http.StatusConflict, "start a hands-on session first")
		return
	}
	b, ok := s.getBank(snap.BankID)
	if !ok || b.ExamType != bank.TypeHandsOn {
		writeErr(w, http.StatusBadRequest, "reset applies to hands-on banks only")
		return
	}
	aq := s.activeQuestionID(snap)
	var qids []string
	if aq != "" {
		qids = []string{aq}
	}
	s.labMu.Lock()
	s.wipeLabNamespaces(r.Context())
	_ = exec.CommandContext(r.Context(), "sh", "-c", "rm -f /opt/course/kf-* /opt/backup/etcd.snapshot").Run()
	s.savedQResults = map[string]grader.QuestionResult{}
	s.activeSeededQID = aq
	seeded := s.runSeedAll(r.Context(), b, qids, snap.Params)
	s.labMu.Unlock()
	if b.ID == "capstone-incidents" && len(qids) > 0 {
		s.stageLocalCapstoneFiles(b, qids, snap.Params)
	}
	_ = s.diff.RefreshBaselineAfterReset()
	writeJSON(w, http.StatusOK, map[string]any{"reset": true, "seeded": seeded})
}

// handleResetOne re-seeds a single task cleanly (Training mode only).
func (s *Server) handleResetOne(w http.ResponseWriter, r *http.Request) {
	snap := s.sessions.Snapshot()
	if snap.Status != session.StateRunning || !session.HelpAllowed(snap.Mode) {
		writeErr(w, http.StatusForbidden, "per-task reset is only available in training mode")
		return
	}
	qid := r.PathValue("id")
	b, ok := s.getBank(snap.BankID)
	if !ok || !slices.Contains(snap.QuestionIDs, qid) {
		writeErr(w, http.StatusNotFound, "question not in active session")
		return
	}
	s.labMu.Lock()
	delete(s.savedQResults, qid)
	s.wipeLabNamespaces(r.Context())
	s.activeSeededQID = qid
	res := s.runSeedAll(r.Context(), b, []string{qid}, snap.Params)
	s.labMu.Unlock()
	if b.ID == "capstone-incidents" {
		s.stageLocalCapstoneFiles(b, []string{qid}, snap.Params)
	}
	_ = s.diff.RefreshBaselineAfterReset()
	writeJSON(w, http.StatusOK, map[string]any{"id": qid, "seeded": res})
}

// handleLabOverview returns live non-system Pods, Services, and Warning Events from k3s.
func (s *Server) handleLabOverview(w http.ResponseWriter, r *http.Request) {
	type podInfo struct {
		Namespace string `json:"namespace"`
		Name      string `json:"name"`
		Status    string `json:"status"`
		Ready     string `json:"ready"`
	}
	type svcInfo struct {
		Namespace string `json:"namespace"`
		Name      string `json:"name"`
		Type      string `json:"type"`
		ClusterIP string `json:"clusterIP"`
		Ports     string `json:"ports"`
	}
	type evtInfo struct {
		Namespace string `json:"namespace"`
		Reason    string `json:"reason"`
		Object    string `json:"object"`
		Message   string `json:"message"`
	}
	if !s.clusterReady() {
		writeJSON(w, http.StatusOK, map[string]any{"ready": false, "pods": []podInfo{}, "services": []svcInfo{}, "events": []evtInfo{}})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	skipNS := map[string]bool{"kube-system": true, "kube-public": true, "kube-node-lease": true}

	pods := []podInfo{}
	if out, err := exec.CommandContext(ctx, "kubectl", "--kubeconfig", s.cfg.Kubeconfig, "get", "pods", "-A", "-o", "json").Output(); err == nil {
		var doc struct {
			Items []struct {
				Metadata struct {
					Namespace string `json:"namespace"`
					Name      string `json:"name"`
				} `json:"metadata"`
				Status struct {
					Phase             string `json:"phase"`
					ContainerStatuses []struct {
						Ready bool `json:"ready"`
						State struct {
							Waiting *struct {
								Reason string `json:"reason"`
							} `json:"waiting"`
						} `json:"state"`
					} `json:"containerStatuses"`
				} `json:"status"`
			} `json:"items"`
		}
		if json.Unmarshal(out, &doc) == nil {
			for _, it := range doc.Items {
				if skipNS[it.Metadata.Namespace] {
					continue
				}
				ready := 0
				status := it.Status.Phase
				for _, cs := range it.Status.ContainerStatuses {
					if cs.Ready {
						ready++
					}
					if cs.State.Waiting != nil && cs.State.Waiting.Reason != "" {
						status = cs.State.Waiting.Reason
					}
				}
				pods = append(pods, podInfo{
					Namespace: it.Metadata.Namespace,
					Name:      it.Metadata.Name,
					Status:    status,
					Ready:     strconv.Itoa(ready) + "/" + strconv.Itoa(len(it.Status.ContainerStatuses)),
				})
			}
		}
	}

	svcs := []svcInfo{}
	if out, err := exec.CommandContext(ctx, "kubectl", "--kubeconfig", s.cfg.Kubeconfig, "get", "svc", "-A", "-o", "json").Output(); err == nil {
		var doc struct {
			Items []struct {
				Metadata struct {
					Namespace string `json:"namespace"`
					Name      string `json:"name"`
				} `json:"metadata"`
				Spec struct {
					Type      string `json:"type"`
					ClusterIP string `json:"clusterIP"`
					Ports     []struct {
						Port     int    `json:"port"`
						Protocol string `json:"protocol"`
					} `json:"ports"`
				} `json:"spec"`
			} `json:"items"`
		}
		if json.Unmarshal(out, &doc) == nil {
			for _, it := range doc.Items {
				if skipNS[it.Metadata.Namespace] || (it.Metadata.Namespace == "default" && it.Metadata.Name == "kubernetes") {
					continue
				}
				var ps []string
				for _, p := range it.Spec.Ports {
					ps = append(ps, strconv.Itoa(p.Port)+"/"+p.Protocol)
				}
				svcs = append(svcs, svcInfo{
					Namespace: it.Metadata.Namespace,
					Name:      it.Metadata.Name,
					Type:      it.Spec.Type,
					ClusterIP: it.Spec.ClusterIP,
					Ports:     strings.Join(ps, ", "),
				})
			}
		}
	}

	evts := []evtInfo{}
	if out, err := exec.CommandContext(ctx, "kubectl", "--kubeconfig", s.cfg.Kubeconfig, "get", "events", "-A", "--field-selector=type=Warning", "-o", "json").Output(); err == nil {
		var doc struct {
			Items []struct {
				Metadata struct {
					Namespace string `json:"namespace"`
				} `json:"metadata"`
				Reason         string `json:"reason"`
				Message        string `json:"message"`
				InvolvedObject struct {
					Kind string `json:"kind"`
					Name string `json:"name"`
				} `json:"involvedObject"`
			} `json:"items"`
		}
		if json.Unmarshal(out, &doc) == nil {
			for _, it := range doc.Items {
				if skipNS[it.Metadata.Namespace] {
					continue
				}
				evts = append(evts, evtInfo{
					Namespace: it.Metadata.Namespace,
					Reason:    it.Reason,
					Object:    it.InvolvedObject.Kind + "/" + it.InvolvedObject.Name,
					Message:   it.Message,
				})
				if len(evts) >= 20 {
					break
				}
			}
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"ready":    true,
		"pods":     pods,
		"services": svcs,
		"events":   evts,
	})
}

// handleLabHealth reports live readiness of k3s, Gateway API CRDs, kf-proxy, and kf-desktop.
func (s *Server) handleLabHealth(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	gatewayCRDs := 0
	if s.cfg.Kubeconfig != "" {
		if out, err := exec.CommandContext(ctx, "kubectl", "--kubeconfig", s.cfg.Kubeconfig, "get", "crd", "-o", "name").Output(); err == nil {
			for _, line := range strings.Split(string(out), "\n") {
				if strings.Contains(line, "gateway.networking.k8s.io") {
					gatewayCRDs++
				}
			}
		}
	}

	desktopOK := false
	if s.cfg.DesktopAddr != "" {
		if resp, err := http.Get("http://" + s.cfg.DesktopAddr + "/vnc.html"); err == nil {
			desktopOK = resp.StatusCode == http.StatusOK
			_ = resp.Body.Close()
		}
	}
	openerOK := false
	if s.cfg.OpenerAddr != "" {
		if resp, err := http.Get("http://" + s.cfg.OpenerAddr + "/healthz"); err == nil {
			openerOK = resp.StatusCode == http.StatusOK
			_ = resp.Body.Close()
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"clusterReady": s.clusterReady(),
		"gatewayCRDs":  gatewayCRDs,
		"desktopReady": desktopOK,
		"openerReady":  openerOK,
		"proxyAddr":    s.cfg.ProxyAddr,
	})
}

// handleDocsOpen opens an allowlisted official docs URL inside the VNC desktop's Firefox ESR.
func (s *Server) handleDocsOpen(w http.ResponseWriter, r *http.Request) {
	if s.cfg.OpenerAddr == "" {
		writeErr(w, http.StatusServiceUnavailable, "desktop browser opener is not enabled")
		return
	}
	snap := s.sessions.Snapshot()
	if snap.Status != session.StateRunning {
		writeErr(w, http.StatusForbidden, "start an exam session to open docs inside the desktop browser")
		return
	}
	var req struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	u, err := url.Parse(strings.TrimSpace(req.URL))
	if err != nil || u.Scheme != "https" || u.Host == "" {
		writeErr(w, http.StatusBadRequest, "only valid https URLs are allowed")
		return
	}
	if !docsproxy.DefaultRules().AllowedURL(u.Host, u.Path) {
		writeErr(w, http.StatusForbidden, "blocked by kube-forge docs allowlist policy")
		return
	}
	payload, _ := json.Marshal(map[string]string{"url": u.String()})
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	oReq, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://"+s.cfg.OpenerAddr+"/open", strings.NewReader(string(payload)))
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	oReq.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(oReq)
	if err != nil {
		writeErr(w, http.StatusBadGateway, "could not reach desktop browser opener")
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		writeErr(w, http.StatusBadGateway, "desktop browser opener refused request")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleSystem(w http.ResponseWriter, r *http.Request) {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)

	var hostTotalMB int64
	if out, err := exec.CommandContext(r.Context(), "sysctl", "-n", "hw.memsize").Output(); err == nil {
		if b, err := strconv.ParseInt(strings.TrimSpace(string(out)), 10, 64); err == nil {
			hostTotalMB = b / (1024 * 1024)
		}
	}
	if hostTotalMB == 0 {
		if raw, err := os.ReadFile("/proc/meminfo"); err == nil {
			for _, line := range strings.Split(string(raw), "\n") {
				if strings.HasPrefix(line, "MemTotal:") {
					fields := strings.Fields(line)
					if len(fields) >= 2 {
						if kb, err := strconv.ParseInt(fields[1], 10, 64); err == nil {
							hostTotalMB = kb / 1024
						}
					}
					break
				}
			}
		}
	}

	var dockerMemMB int64
	var dockerVer string
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if out, err := exec.CommandContext(ctx, "docker", "info", "--format", "{{.MemTotal}}").Output(); err == nil {
		if b, err := strconv.ParseInt(strings.TrimSpace(string(out)), 10, 64); err == nil {
			dockerMemMB = b / (1024 * 1024)
		}
	}
	if out, err := exec.CommandContext(ctx, "docker", "version", "--format", "{{.Server.Version}}").Output(); err == nil {
		dockerVer = strings.TrimSpace(string(out))
	}

	var orbMemMB int64
	if out, err := exec.CommandContext(ctx, "orbctl", "config", "get", "memory_mib").Output(); err == nil {
		if mb, err := strconv.ParseInt(strings.TrimSpace(string(out)), 10, 64); err == nil {
			orbMemMB = mb
		}
	}

	totalQ := 0
	for _, b := range s.banks {
		totalQ += len(b.Questions)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"os":              runtime.GOOS,
		"arch":            runtime.GOARCH,
		"cpus":            runtime.NumCPU(),
		"hostRamMB":       hostTotalMB,
		"processAllocMB":  float64(ms.Alloc) / (1024 * 1024),
		"dockerVersion":   dockerVer,
		"dockerRamMB":     dockerMemMB,
		"orbstackLimitMB": orbMemMB,
		"totalQuestions":  totalQ,
		"profile":         s.cfg.Profile,
	})
}

func (s *Server) handleBanks(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	type summary struct {
		ID            string         `json:"id"`
		Title         string         `json:"title"`
		Certification string         `json:"certification"`
		Description   string         `json:"description,omitempty"`
		ExamType      string         `json:"examType"`
		DurationSec   int            `json:"durationSeconds"`
		MasterySec    int            `json:"masterySeconds"`
		PassingScore  int            `json:"passingScore"`
		K8sVersion    string         `json:"kubernetesVersion,omitempty"`
		PoolSize      int            `json:"poolSize"`
		ExamLength    int            `json:"examLength"`
		Provider      string         `json:"provider"`
		Addons        []string       `json:"addons,omitempty"`
		Parameterized bool           `json:"parameterized"`
		Domains       []string       `json:"domains"`
		DomainWeights map[string]int `json:"domainWeights,omitempty"`
		PoolDigest    string         `json:"poolDigest"`
	}
	out := make([]summary, 0, len(s.order))
	for _, id := range s.order {
		b := s.banks[id]
		param := false
		domSeen := map[string]bool{}
		var doms []string
		for _, q := range b.Questions {
			if len(q.Params) > 0 {
				param = true
			}
			if !domSeen[q.Domain] {
				domSeen[q.Domain] = true
				doms = append(doms, q.Domain)
			}
		}
		el := b.ExamLength
		if el <= 0 || el > len(b.Questions) {
			el = len(b.Questions)
		}
		out = append(out, summary{
			ID:            b.ID,
			Title:         b.Title,
			Certification: b.Certification,
			Description:   b.Description,
			ExamType:      b.ExamType,
			DurationSec:   int(b.Duration.Seconds()),
			MasterySec:    int(b.MasteryDur.Seconds()),
			PassingScore:  b.PassingScore,
			K8sVersion:    b.K8sVersion,
			PoolSize:      len(b.Questions),
			ExamLength:    el,
			Provider:      b.Environment.Provider,
			Addons:        b.Environment.Addons,
			Parameterized: param,
			Domains:       doms,
			DomainWeights: b.DomainWeights,
			PoolDigest:    b.PoolDigest(),
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"banks": out})
}

func (s *Server) handleBankDetail(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	b, ok := s.getBank(id)
	if !ok {
		writeErr(w, http.StatusNotFound, "unknown bank")
		return
	}
	tips, hasTips := b.ReadTips()
	writeJSON(w, http.StatusOK, map[string]any{
		"id":            b.ID,
		"title":         b.Title,
		"certification": b.Certification,
		"examType":      b.ExamType,
		"durationSec":   int(b.Duration.Seconds()),
		"masterySec":    int(b.MasteryDur.Seconds()),
		"passingScore":  b.PassingScore,
		"domainWeights": b.DomainWeights,
		"environment":   b.Environment,
		"poolDigest":    b.PoolDigest(),
		"hasTips":       hasTips,
		"tips":          tips,
	})
}

func (s *Server) handleGetSession(w http.ResponseWriter, _ *http.Request) {
	snap := s.sessions.Snapshot()
	if snap.Status == session.StateIdle {
		writeJSON(w, http.StatusOK, snap)
		return
	}
	b, ok := s.getBank(snap.BankID)
	if !ok {
		writeJSON(w, http.StatusOK, snap)
		return
	}
	type qMeta struct {
		ID            string            `json:"id"`
		Title         string            `json:"title"`
		Domain        string            `json:"domain"`
		Weight        int               `json:"weight"`
		TargetSeconds int               `json:"targetSeconds,omitempty"`
		Multi         bool              `json:"multi,omitempty"`
		Params        map[string]string `json:"params,omitempty"`
		HintCount     int               `json:"hintCount"`
	}
	var qs []qMeta
	for _, qid := range snap.QuestionIDs {
		q, ok := b.FindQuestion(qid)
		if !ok {
			continue
		}
		hints, _ := b.ReadHints(qid, snap.Params[qid])
		qs = append(qs, qMeta{
			ID:            q.ID,
			Title:         q.Title,
			Domain:        q.Domain,
			Weight:        q.Weight,
			TargetSeconds: q.TargetSeconds,
			Multi:         q.Multi,
			Params:        snap.Params[qid],
			HintCount:     len(hints),
		})
	}
	now := time.Now()
	writeJSON(w, http.StatusOK, map[string]any{
		"state":            snap.Status,
		"bankId":           snap.BankID,
		"bankTitle":        b.Title,
		"certification":    b.Certification,
		"examType":         b.ExamType,
		"mode":             snap.Mode,
		"seed":             snap.Seed,
		"retryOfSeed":      snap.RetryOfSeed,
		"poolDigest":       snap.PoolDigest,
		"startedAt":        snap.StartedAt,
		"endedAt":          snap.EndedAt,
		"durationSeconds":  snap.DurationSeconds,
		"remainingSeconds": snap.RemainingSeconds(now),
		"expired":          snap.Expired(now),
		"answers":          snap.Answers,
		"questions":        qs,
		"helpAllowed":      session.HelpAllowed(snap.Mode),
		"gradesPerTask":    session.GradesPerTask(snap.Mode),
	})
}

func randomHexSeed() string {
	var b [3]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func sameParamsMap(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

func (s *Server) handleStart(w http.ResponseWriter, r *http.Request) {
	var req struct {
		BankID       string   `json:"bankId"`
		Mode         string   `json:"mode"`
		Seed         string   `json:"seed"`
		Domains      []string `json:"domains"`
		AdaptiveWeak bool     `json:"adaptiveWeak"`
		QuestionIDs  []string `json:"questionIds"`
		RetryOfSeed  string   `json:"retryOfSeed"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if req.Mode == "" {
		req.Mode = session.ModeExam
	}
	if !session.ValidMode(req.Mode) {
		writeErr(w, http.StatusBadRequest, "mode must be training, mastery, or exam")
		return
	}
	b, ok := s.getBank(req.BankID)
	if !ok {
		writeErr(w, http.StatusNotFound, "unknown bank")
		return
	}
	// UX pointer gate for hands-on exams.
	if b.ExamType == bank.TypeHandsOn && r.Header.Get("X-Sim-Pointer") == "coarse" {
		writeJSON(w, http.StatusConflict, map[string]string{
			"code":  "desktop_required",
			"error": "hands-on labs require a keyboard and desktop viewport",
		})
		return
	}
	var dr draw.Result
	var err error
	if len(req.QuestionIDs) > 0 {
		// Retry Failed Mode: keep the exact failed concept IDs, but guarantee a fresh seed
		// with different namespaces and resource names so candidates test understanding, not recall.
		seen := map[string]bool{}
		picked := make([]bank.Question, 0, len(req.QuestionIDs))
		qids := make([]string, 0, len(req.QuestionIDs))
		for _, id := range req.QuestionIDs {
			id = strings.TrimSpace(id)
			if id == "" || seen[id] {
				continue
			}
			q, found := b.FindQuestion(id)
			if !found {
				writeErr(w, http.StatusBadRequest, "unknown question id: "+id)
				return
			}
			seen[id] = true
			picked = append(picked, q)
			qids = append(qids, id)
		}
		if len(qids) == 0 {
			writeErr(w, http.StatusBadRequest, "questionIds must not be empty")
			return
		}
		prevSeed := strings.TrimSpace(req.RetryOfSeed)
		chosenSeed := strings.TrimSpace(req.Seed)
		params := make(map[string]map[string]string, len(picked))
		if chosenSeed == "" {
			for attempt := 0; attempt < 24; attempt++ {
				cand := randomHexSeed()
				if prevSeed != "" && strings.EqualFold(cand, prevSeed) {
					continue
				}
				allDifferent := true
				candParams := make(map[string]map[string]string, len(picked))
				for _, q := range picked {
					np := bank.ResolveParams(cand, q)
					candParams[q.ID] = np
					if prevSeed != "" && len(q.Params) > 0 {
						op := bank.ResolveParams(prevSeed, q)
						if sameParamsMap(op, np) {
							allDifferent = false
						}
					}
				}
				chosenSeed = cand
				params = candParams
				if prevSeed == "" || allDifferent {
					break
				}
			}
		} else {
			for _, q := range picked {
				params[q.ID] = bank.ResolveParams(chosenSeed, q)
			}
		}
		dr = draw.Result{
			Seed:        chosenSeed,
			PoolDigest:  b.PoolDigest(),
			QuestionIDs: qids,
			Params:      params,
		}
	} else {
		var weak map[string]float64
		if req.AdaptiveWeak {
			weak = s.history.WeakBoost(b.ID)
		}
		dr, err = draw.Draw(b, draw.Options{
			Seed:         req.Seed,
			DomainFilter: req.Domains,
			WeakBoost:    weak,
		})
		if err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	dur := b.Duration
	if req.Mode == session.ModeMastery {
		dur = b.MasteryDur
	}
	st, err := s.sessions.Start(b.ID, req.Mode, dr.Seed, dr.PoolDigest, req.Domains, dr.QuestionIDs, dr.Params, dur)
	if err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	if req.RetryOfSeed != "" {
		_ = s.sessions.SetRetryOfSeed(req.RetryOfSeed)
		st.RetryOfSeed = req.RetryOfSeed
	}
	var seeded []seedResult
	s.labMu.Lock()
	s.savedQResults = map[string]grader.QuestionResult{}
	s.activeSeededQID = ""
	if b.ExamType == bank.TypeHandsOn && s.clusterReady() && len(dr.QuestionIDs) > 0 {
		s.wipeLabNamespaces(r.Context())
		_ = exec.CommandContext(r.Context(), "sh", "-c", "rm -f /opt/course/kf-* /opt/backup/etcd.snapshot").Run()
		firstQ := dr.QuestionIDs[0]
		seeded = s.runSeedAll(r.Context(), b, []string{firstQ}, dr.Params)
		s.activeSeededQID = firstQ
	} else if b.ID == "capstone-incidents" && len(dr.QuestionIDs) > 0 {
		firstQ := dr.QuestionIDs[0]
		s.stageLocalCapstoneFiles(b, []string{firstQ}, dr.Params)
		s.activeSeededQID = firstQ
	}
	s.labMu.Unlock()
	_ = s.diff.SnapshotBaseline()
	writeJSON(w, http.StatusOK, map[string]any{
		"state":           st.Status,
		"bankId":          st.BankID,
		"mode":            st.Mode,
		"seed":            st.Seed,
		"retryOfSeed":     st.RetryOfSeed,
		"poolDigest":      st.PoolDigest,
		"questionIds":     st.QuestionIDs,
		"params":          st.Params,
		"startedAt":       st.StartedAt,
		"durationSeconds": st.DurationSeconds,
		"seeded":          seeded,
	})
}

func (s *Server) handleEnd(w http.ResponseWriter, r *http.Request) {
	snap, err := s.sessions.End()
	if err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	b, ok := s.getBank(snap.BankID)
	if !ok {
		writeErr(w, http.StatusInternalServerError, "active bank missing")
		return
	}
	elapsed := int(snap.EndedAt.Sub(snap.StartedAt).Seconds())
	res := grader.Grade(r.Context(), b, snap.QuestionIDs, grader.Options{
		Workers:     s.cfg.GradeWorkers,
		Runner:      grader.LocalRunner{Kubeconfig: s.cfg.Kubeconfig},
		Params:      snap.Params,
		Answers:     snap.Answers,
		TimeSpent:   snap.TimeSpent,
		Mode:        snap.Mode,
		Seed:        snap.Seed,
		DurationSec: snap.DurationSeconds,
		ElapsedSec:  elapsed,
	})
	res = s.mergeSavedResults(b, res)
	s.sessions.SetResults(res)
	if session.Recorded(snap.Mode) {
		doms := make([]history.DomainScore, 0, len(res.Domains))
		for _, d := range res.Domains {
			doms = append(doms, history.DomainScore{Domain: d.Domain, Earned: d.Earned, Total: d.Total})
		}
		var failedIDs []string
		for _, qr := range res.Questions {
			if qr.Verdict != "correct" {
				failedIDs = append(failedIDs, qr.ID)
			}
		}
		_, _ = s.history.Record(history.Attempt{
			BankID:         b.ID,
			Certification:  b.Certification,
			Mode:           snap.Mode,
			Seed:           snap.Seed,
			Date:           res.GradedAt,
			ElapsedSeconds: elapsed,
			Percent:        res.Percent,
			PassingScore:   res.PassingScore,
			Passed:         res.Passed,
			Domains:        doms,
			FailedIDs:      failedIDs,
		})
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleReset(w http.ResponseWriter, r *http.Request) {
	if err := s.sessions.Reset(); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.labMu.Lock()
	s.activeSeededQID = ""
	s.savedQResults = map[string]grader.QuestionResult{}
	s.labMu.Unlock()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()
		s.labMu.Lock()
		if s.activeSeededQID == "" {
			s.wipeLabNamespaces(ctx)
			_ = exec.CommandContext(ctx, "sh", "-c", "rm -f /opt/course/kf-* /opt/backup/etcd.snapshot").Run()
		}
		s.labMu.Unlock()
	}()
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleFocus(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Question string `json:"question"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Question == "" {
		writeErr(w, http.StatusBadRequest, "question required")
		return
	}
	if err := s.sessions.Focus(req.Question); err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	snap := s.sessions.Snapshot()
	if b, ok := s.getBank(snap.BankID); ok && b.ExamType == bank.TypeHandsOn {
		s.labMu.Lock()
		prev := s.activeSeededQID
		if prev != req.Question {
			if s.clusterReady() {
				// Preserve the leaving lab's live grade so End & Grade / Check All still credits solved tasks.
				if prev != "" && b.ID != "capstone-incidents" && slices.Contains(snap.QuestionIDs, prev) {
					gctx, gcancel := context.WithTimeout(r.Context(), 15*time.Second)
					gres := grader.Grade(gctx, b, []string{prev}, grader.Options{
						Workers: 1,
						Runner:  grader.LocalRunner{Kubeconfig: s.cfg.Kubeconfig},
						Params:  snap.Params,
						Answers: snap.Answers,
						Mode:    snap.Mode,
						Seed:    snap.Seed,
					})
					gcancel()
					if len(gres.Questions) > 0 {
						s.savedQResults[prev] = gres.Questions[0]
					}
				}
				s.wipeLabNamespaces(r.Context())
				_ = s.runSeedAll(r.Context(), b, []string{req.Question}, snap.Params)
			} else if b.ID == "capstone-incidents" {
				s.stageLocalCapstoneFiles(b, []string{req.Question}, snap.Params)
			}
			s.activeSeededQID = req.Question
		}
		s.labMu.Unlock()
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleQuestion(w http.ResponseWriter, r *http.Request) {
	qid := r.PathValue("id")
	snap := s.sessions.Snapshot()
	if snap.Status == session.StateIdle || !slices.Contains(snap.QuestionIDs, qid) {
		writeErr(w, http.StatusNotFound, "question not in active session")
		return
	}
	b, _ := s.getBank(snap.BankID)
	q, ok := b.FindQuestion(qid)
	if !ok {
		writeErr(w, http.StatusNotFound, "unknown question")
		return
	}
	md, err := b.ReadQuestionMarkdown(qid, snap.Params[qid])
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"id":       q.ID,
		"title":    q.Title,
		"domain":   q.Domain,
		"weight":   q.Weight,
		"markdown": md,
		"params":   snap.Params[qid],
		"options":  q.Options,
		"multi":    q.Multi,
		"docs":     q.Docs,
	})
}

func (s *Server) handleHint(w http.ResponseWriter, r *http.Request) {
	snap := s.sessions.Snapshot()
	if !session.HelpAllowed(snap.Mode) || snap.Status == session.StateIdle {
		writeErr(w, http.StatusForbidden, "hints are only available in training mode")
		return
	}
	qid := r.PathValue("id")
	n, err := strconv.Atoi(r.PathValue("n"))
	if err != nil || n < 1 {
		writeErr(w, http.StatusBadRequest, "invalid hint tier")
		return
	}
	b, _ := s.getBank(snap.BankID)
	hints, err := b.ReadHints(qid, snap.Params[qid])
	if err != nil || n > len(hints) {
		writeErr(w, http.StatusNotFound, "hint not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": qid, "tier": n, "total": len(hints), "markdown": hints[n-1]})
}

func (s *Server) handleSolution(w http.ResponseWriter, r *http.Request) {
	snap := s.sessions.Snapshot()
	if snap.Status != session.StateEnded && !session.HelpAllowed(snap.Mode) {
		writeErr(w, http.StatusForbidden, "solutions unlock after ending the attempt (or in training mode)")
		return
	}
	qid := r.PathValue("id")
	b, _ := s.getBank(snap.BankID)
	if b == nil {
		writeErr(w, http.StatusNotFound, "no active bank")
		return
	}
	q, ok := b.FindQuestion(qid)
	if !ok || !slices.Contains(snap.QuestionIDs, qid) {
		writeErr(w, http.StatusNotFound, "question not found")
		return
	}
	md, err := b.ReadSolution(qid, snap.Params[qid])
	if err != nil {
		writeErr(w, http.StatusNotFound, "solution not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": qid, "markdown": md, "docs": q.Docs})
}

func (s *Server) handleAnswer(w http.ResponseWriter, r *http.Request) {
	qid := r.PathValue("id")
	var req struct {
		Selected []int `json:"selected"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if err := s.sessions.SetAnswer(qid, req.Selected); err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": qid, "selected": req.Selected})
}

func (s *Server) handleCheckOne(w http.ResponseWriter, r *http.Request) {
	snap := s.sessions.Snapshot()
	if snap.Status != session.StateRunning || !session.GradesPerTask(snap.Mode) {
		writeErr(w, http.StatusForbidden, "mid-attempt grading is only available in training mode")
		return
	}
	qid := r.PathValue("id")
	b, _ := s.getBank(snap.BankID)
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res := grader.Grade(ctx, b, []string{qid}, grader.Options{
		Workers: 1,
		Runner:  grader.LocalRunner{Kubeconfig: s.cfg.Kubeconfig},
		Params:  snap.Params,
		Answers: snap.Answers,
		Mode:    snap.Mode,
		Seed:    snap.Seed,
	})
	if len(res.Questions) == 0 {
		writeErr(w, http.StatusNotFound, "question not found")
		return
	}
	s.labMu.Lock()
	s.savedQResults[qid] = res.Questions[0]
	s.labMu.Unlock()
	writeJSON(w, http.StatusOK, res.Questions[0])
}

func (s *Server) handleResults(w http.ResponseWriter, _ *http.Request) {
	res := s.sessions.Results()
	if res == nil {
		writeErr(w, http.StatusNotFound, "no results yet")
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleAnalytics(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	passing := make(map[string]int, len(s.banks))
	for id, b := range s.banks {
		passing[id] = b.PassingScore
	}
	s.mu.RUnlock()
	writeJSON(w, http.StatusOK, s.history.ComputeAnalytics(passing))
}

func (s *Server) handleProxyStats(w http.ResponseWriter, r *http.Request) {
	if s.cfg.ProxyAddr == "" {
		writeJSON(w, http.StatusOK, map[string]any{"available": false, "allowed": 0, "blocked": 0, "recent": []any{}})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+s.cfg.ProxyAddr+"/__kf/stats", nil)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"available": false, "allowed": 0, "blocked": 0, "recent": []any{}})
		return
	}
	// Bypass any HTTP_PROXY env var since we are querying kf-proxy directly.
	tr := &http.Transport{Proxy: nil}
	client := &http.Client{Transport: tr, Timeout: 2 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"available": false, "allowed": 0, "blocked": 0, "recent": []any{}})
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		writeJSON(w, http.StatusOK, map[string]any{"available": false, "allowed": 0, "blocked": 0, "recent": []any{}})
		return
	}
	var st docsproxy.ProxyStats
	if err := json.NewDecoder(resp.Body).Decode(&st); err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"available": false, "allowed": 0, "blocked": 0, "recent": []any{}})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"available": true,
		"allowed":   st.Allowed,
		"blocked":   st.Blocked,
		"recent":    st.Recent,
	})
}

func (s *Server) handleHistory(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"attempts": s.history.List()})
}

func (s *Server) handleHistoryExport(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Disposition", `attachment; filename="kube-forge-history.json"`)
	writeJSON(w, http.StatusOK, s.history.List())
}

func (s *Server) handleHistoryImport(w http.ResponseWriter, r *http.Request) {
	var incoming []history.Attempt
	if err := json.NewDecoder(r.Body).Decode(&incoming); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON array")
		return
	}
	added, err := s.history.MergeImport(incoming)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"added": added})
}

func (s *Server) handleHistoryClear(w http.ResponseWriter, _ *http.Request) {
	if err := s.history.Clear(); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleUpdateStatus(w http.ResponseWriter, r *http.Request) {
	force := r.URL.Query().Get("force") == "1"
	st := s.updater.Check(r.Context(), force)
	writeJSON(w, http.StatusOK, st)
}

func (s *Server) handleUpdateApply(w http.ResponseWriter, _ *http.Request) {
	st, err := s.updater.StartApply()
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]any{
			"error":  err.Error(),
			"status": st,
		})
		return
	}
	writeJSON(w, http.StatusAccepted, st)
}

func (s *Server) handleUpdateReloadBanks(w http.ResponseWriter, _ *http.Request) {
	banks, questions, err := s.updater.ReloadBanks()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"bankCount":      banks,
		"totalQuestions": questions,
	})
}

func (s *Server) handleUpdateDismiss(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Commit string `json:"commit"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	writeJSON(w, http.StatusOK, s.updater.Dismiss(body.Commit))
}

func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
	if s.cfg.StaticDir != "" {
		clean := filepath.Clean(strings.TrimPrefix(r.URL.Path, "/"))
		target := filepath.Join(s.cfg.StaticDir, clean)
		if info, err := os.Stat(target); err == nil && !info.IsDir() {
			if clean == "index.html" || clean == "version.json" || clean == "sw.js" {
				w.Header().Set("Cache-Control", "no-cache, must-revalidate")
			}
			http.ServeFile(w, r, target)
			return
		}
		index := filepath.Join(s.cfg.StaticDir, "index.html")
		if _, err := os.Stat(index); err == nil {
			w.Header().Set("Cache-Control", "no-cache, must-revalidate")
			http.ServeFile(w, r, index)
			return
		}
	}
	if s.cfg.StaticFS != nil {
		http.FileServer(http.FS(s.cfg.StaticFS)).ServeHTTP(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(`<!doctype html><html><body style="font-family:system-ui;padding:2rem"><h1>kube-forge API is running</h1><p>Build the UI with <code>cd web &amp;&amp; npm install &amp;&amp; npm run build</code>, or inspect <a href="/api/banks">/api/banks</a>.</p></body></html>`))
}

func (s *Server) getBank(id string) (*bank.Bank, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, ok := s.banks[id]
	return b, ok
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
