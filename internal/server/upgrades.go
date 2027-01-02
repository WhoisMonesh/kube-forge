package server

import (
	"crypto/rand"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"kube-forge/internal/bank"
	"kube-forge/internal/grader"
	"kube-forge/internal/session"
)

// ---------- 1. Multi-Cluster Context Switching ----------

type clusterContext struct {
	Name      string `json:"name"`
	Cluster   string `json:"cluster"`
	Namespace string `json:"namespace"`
	Region    string `json:"region"`
	Version   string `json:"version"`
	Role      string `json:"role"`
	Active    bool   `json:"active"`
	Live      bool   `json:"live"`
}

func (s *Server) listClusterContexts() (string, []clusterContext) {
	s.upgradeMu.RLock()
	active := s.activeContext
	s.upgradeMu.RUnlock()
	if active == "" {
		active = "kf-prod-east"
	}

	out := []clusterContext{
		{Name: "kf-prod-east", Cluster: "prod-east-eks", Namespace: "sev1-checkout", Region: "us-east-1", Version: "v1.34.0", Role: "production", Live: s.clusterReady()},
		{Name: "kf-staging-west", Cluster: "staging-west-k3s", Namespace: "edge-ingress", Region: "us-west-2", Version: "v1.34.0", Role: "staging", Live: false},
		{Name: "kf-dr-eu", Cluster: "dr-eu-cluster", Namespace: "api-tier", Region: "eu-central-1", Version: "v1.33.8", Role: "disaster-recovery", Live: false},
	}

	// Append real kubeconfig contexts if kubectl is reachable.
	if s.cfg.Kubeconfig != "" {
		if raw, err := exec.Command("kubectl", "--kubeconfig", s.cfg.Kubeconfig, "config", "get-contexts", "-o", "name").Output(); err == nil {
			for _, ln := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
				name := strings.TrimSpace(ln)
				if name == "" {
					continue
				}
				exists := false
				for _, c := range out {
					if c.Name == name {
						exists = true
						break
					}
				}
				if !exists {
					out = append(out, clusterContext{Name: name, Cluster: name, Namespace: "default", Region: "local", Version: "live", Role: "kubeconfig", Live: true})
				}
			}
		}
	}

	for i := range out {
		out[i].Active = out[i].Name == active
	}
	return active, out
}

func (s *Server) handleClusterContexts(w http.ResponseWriter, _ *http.Request) {
	active, list := s.listClusterContexts()
	writeJSON(w, http.StatusOK, map[string]any{
		"active":   active,
		"contexts": list,
	})
}

func (s *Server) handleUseContext(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Context string `json:"context"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Context) == "" {
		writeErr(w, http.StatusBadRequest, "context name required")
		return
	}
	ctxName := strings.TrimSpace(req.Context)
	s.upgradeMu.Lock()
	s.activeContext = ctxName
	s.upgradeMu.Unlock()

	if s.cfg.Kubeconfig != "" {
		_ = exec.Command("kubectl", "--kubeconfig", s.cfg.Kubeconfig, "config", "use-context", ctxName).Run()
	}
	active, list := s.listClusterContexts()
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"active":   active,
		"contexts": list,
	})
}

// ---------- 2. Live Streaming Cluster Watch (SSE) ----------

func (s *Server) handleEventsStream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeErr(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	send := func() {
		nodes, edges, drills, summary, events := s.buildTopologySnapshot()
		payload, _ := json.Marshal(map[string]any{
			"time":    time.Now().UTC().Format(time.RFC3339),
			"summary": summary,
			"nodes":   nodes,
			"edges":   edges,
			"drills":  drills,
			"events":  events,
		})
		_, _ = fmt.Fprintf(w, "event: topology\ndata: %s\n\n", payload)
		flusher.Flush()
	}

	send()
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			send()
		}
	}
}

// ---------- 4. Security Events Panel (Falco + K8s Audit JSON) ----------

type securityEvent struct {
	ID        string `json:"id"`
	Time      string `json:"time"`
	Source    string `json:"source"`   // falco | audit | psa
	Severity  string `json:"severity"` // CRITICAL | ERROR | WARNING | INFO
	Rule      string `json:"rule"`
	Namespace string `json:"namespace"`
	Resource  string `json:"resource"`
	User      string `json:"user"`
	Message   string `json:"message"`
}

func (s *Server) handleSecurityEvents(w http.ResponseWriter, r *http.Request) {
	sevFilter := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("severity")))
	now := time.Now().UTC()
	s.chaosMu.RLock()
	active := make(map[string]bool, len(s.activeChaos))
	for k, v := range s.activeChaos {
		active[k] = v
	}
	s.chaosMu.RUnlock()

	events := []securityEvent{
		{ID: "sec-100", Time: now.Add(-18 * time.Second).Format("15:04:05"), Source: "audit", Severity: "INFO", Rule: "PolicyLoaded", Namespace: "kube-system", Resource: "policy/audit.k8s.io", User: "system:apiserver", Message: "Audit policy active (Metadata level on secrets, RequestResponse on RBAC mutations)."},
		{ID: "sec-101", Time: now.Add(-12 * time.Second).Format("15:04:05"), Source: "psa", Severity: "WARNING", Rule: "RestrictedProfileCheck", Namespace: "sev1-checkout", Resource: "deployment/checkout", User: "system:serviceaccount:kube-system:deployment-controller", Message: "Verified runAsNonRoot=true, allowPrivilegeEscalation=false, seccompProfile=RuntimeDefault."},
		{ID: "sec-102", Time: now.Add(-8 * time.Second).Format("15:04:05"), Source: "falco", Severity: "INFO", Rule: "PackageManagerMonitorActive", Namespace: "all", Resource: "daemonset/falco", User: "root", Message: "Watching container executions for apk, apt-get, yum, and unexpected shell spawns."},
	}
	if active["apiserver-down"] {
		events = append([]securityEvent{{ID: "sec-apiserver", Time: now.Format("15:04:05"), Source: "audit", Severity: "CRITICAL", Rule: "APIServerFlagDrift", Namespace: "kube-system", Resource: "pod/kube-apiserver", User: "system:node", Message: "Detected anonymous-auth / authorization-mode / etcd TLS endpoint misconfiguration!"}}, events...)
	}
	if active["netpol-block"] {
		events = append([]securityEvent{{ID: "sec-netpol", Time: now.Format("15:04:05"), Source: "falco", Severity: "ERROR", Rule: "UnexpectedIngressDrop", Namespace: "api-tier", Resource: "networkpolicy/allow-frontend-to-api", User: "cni", Message: "Repeated TCP SYN drops between frontend tier and backend pods."}}, events...)
	}
	if active["oom-crash"] {
		events = append([]securityEvent{{ID: "sec-oom", Time: now.Format("15:04:05"), Source: "falco", Severity: "ERROR", Rule: "ContainerOOMKilled", Namespace: "sev1-checkout", Resource: "deployment/checkout", User: "kubelet", Message: "Process terminated with exit code 137 (OOMKilled at 16Mi memory limit)."}}, events...)
	}
	if active["metrics-drop"] {
		events = append([]securityEvent{{ID: "sec-metrics", Time: now.Format("15:04:05"), Source: "audit", Severity: "WARNING", Rule: "AlertmanagerBlackhole", Namespace: "observability", Resource: "configmap/alertmanager", User: "platform-bot", Message: "Critical alert route redirected to null-drop receiver."}}, events...)
	}

	if sevFilter != "" && sevFilter != "ALL" {
		filtered := []securityEvent{}
		for _, e := range events {
			if e.Severity == sevFilter {
				filtered = append(filtered, e)
			}
		}
		events = filtered
	}
	writeJSON(w, http.StatusOK, map[string]any{"events": events, "count": len(events)})
}

// ---------- 5. Timed Domain Micro-Drills (Sprints) ----------

type sprintDef struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	BankID      string   `json:"bankId"`
	Minutes     int      `json:"minutes"`
	QuestionIDs []string `json:"questionIds"`
	Difficulty  string   `json:"difficulty"`
}

func sprintCatalog() []sprintDef {
	return []sprintDef{
		{ID: "sprint-gateway", Title: "Gateway API & Traffic Sprint", Description: "HTTPRoute attachments, TLS listeners, selectors, and DNS recovery.", BankID: "capstone-incidents", Minutes: 15, QuestionIDs: []string{"cap01", "cap02", "cap03"}, Difficulty: "SEV-1"},
		{ID: "sprint-rbac", Title: "RBAC & Zero-Trust Sprint", Description: "Least-privilege Roles, SA tokens, Audit Policies, Falco, and seccomp.", BankID: "capstone-incidents", Minutes: 15, QuestionIDs: []string{"cap09", "cap10", "cap11", "cap12"}, Difficulty: "Security"},
		{ID: "sprint-cp", Title: "Control Plane & etcd Sprint", Description: "kube-apiserver static pod flags, kubelet systemd, etcd encryption & PDB.", BankID: "capstone-incidents", Minutes: 15, QuestionIDs: []string{"cap05", "cap06", "cap07", "cap08"}, Difficulty: "Core"},
		{ID: "sprint-scale", Title: "OOM, Quota & HPA Sprint", Description: "Fix OOMKills, exhausted ResourceQuotas, HPA thrash, and CronJob storms.", BankID: "capstone-incidents", Minutes: 10, QuestionIDs: []string{"cap16", "cap17", "cap18"}, Difficulty: "Ops"},
		{ID: "sprint-storage", Title: "StatefulSet, Config & GitOps Sprint", Description: "Repair StorageClasses, PVC access modes, subPath mounts, Helm & Kustomize.", BankID: "capstone-incidents", Minutes: 12, QuestionIDs: []string{"cap13", "cap14", "cap15"}, Difficulty: "Data"},
	}
}

func (s *Server) handleSprints(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"sprints": sprintCatalog()})
}

func (s *Server) handleSprintStart(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "sprint id required")
		return
	}
	var found *sprintDef
	for _, sp := range sprintCatalog() {
		if sp.ID == req.ID {
			cp := sp
			found = &cp
			break
		}
	}
	if found == nil {
		writeErr(w, http.StatusNotFound, "sprint not found")
		return
	}
	b, ok := s.getBank(found.BankID)
	if !ok {
		writeErr(w, http.StatusNotFound, "sprint bank missing")
		return
	}
	var rb [3]byte
	_, _ = rand.Read(rb[:])
	seed := hex.EncodeToString(rb[:])
	params := map[string]map[string]string{}
	for _, qid := range found.QuestionIDs {
		if q, ok := b.FindQuestion(qid); ok {
			params[qid] = bank.ResolveParams(seed, q)
		}
	}
	st, err := s.sessions.Start(b.ID, session.ModeSprint, seed, b.PoolDigest(), nil, found.QuestionIDs, params, time.Duration(found.Minutes)*time.Minute)
	if err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	s.labMu.Lock()
	s.savedQResults = map[string]grader.QuestionResult{}
	s.activeSeededQID = ""
	if b.ExamType == bank.TypeHandsOn && s.clusterReady() && len(found.QuestionIDs) > 0 {
		s.wipeLabNamespaces(r.Context())
		_ = exec.CommandContext(r.Context(), "sh", "-c", "rm -f /opt/course/kf-* /opt/backup/etcd.snapshot").Run()
		firstQ := found.QuestionIDs[0]
		_ = s.runSeedAll(r.Context(), b, []string{firstQ}, params)
		s.activeSeededQID = firstQ
	} else if b.ID == "capstone-incidents" && len(found.QuestionIDs) > 0 {
		firstQ := found.QuestionIDs[0]
		s.stageLocalCapstoneFiles(b, []string{firstQ}, params)
		s.activeSeededQID = firstQ
	}
	s.labMu.Unlock()
	if b.ID == "capstone-incidents" {
		_ = s.diff.SnapshotBaseline()
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"sprint": found,
		"state":  st.Status,
		"seed":   st.Seed,
		"bankId": st.BankID,
	})
}

// ---------- 6. Persistent Exam Snapshot & Resume ----------

type examSnapshot struct {
	ID        string            `json:"id"`
	Label     string            `json:"label"`
	CreatedAt string            `json:"createdAt"`
	Session   session.State     `json:"session"`
	Files     map[string]string `json:"files,omitempty"`
}

func (s *Server) snapshotsDir() string {
	dir := filepath.Join(s.cfg.StateDir, "snapshots")
	_ = os.MkdirAll(dir, 0o700)
	return dir
}

func (s *Server) handleSnapshotsList(w http.ResponseWriter, _ *http.Request) {
	dir := s.snapshotsDir()
	entries, _ := os.ReadDir(dir)
	out := []map[string]any{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		var snap examSnapshot
		if json.Unmarshal(raw, &snap) != nil {
			continue
		}
		out = append(out, map[string]any{
			"id":        snap.ID,
			"label":     snap.Label,
			"createdAt": snap.CreatedAt,
			"bankId":    snap.Session.BankID,
			"seed":      snap.Session.Seed,
			"fileCount": len(snap.Files),
		})
	}
	sort.Slice(out, func(i, j int) bool {
		return fmt.Sprint(out[i]["createdAt"]) > fmt.Sprint(out[j]["createdAt"])
	})
	writeJSON(w, http.StatusOK, map[string]any{"snapshots": out})
}

func (s *Server) handleSnapshotSave(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Label string `json:"label"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	st := s.sessions.Snapshot()
	if st.Status != session.StateRunning {
		writeErr(w, http.StatusConflict, "start an active session before saving a snapshot")
		return
	}
	files := map[string]string{}
	if list, err := s.diff.ListFiles(); err == nil {
		for _, fp := range list {
			if c, rErr := s.diff.ReadFile(fp); rErr == nil {
				files[fp] = c
			}
		}
	}
	id := "snap-" + time.Now().UTC().Format("20060102-150405")
	label := strings.TrimSpace(req.Label)
	if label == "" {
		label = fmt.Sprintf("%s (%s)", st.BankID, st.Seed)
	}
	snap := examSnapshot{ID: id, Label: label, CreatedAt: time.Now().UTC().Format(time.RFC3339), Session: st, Files: files}
	raw, _ := json.MarshalIndent(snap, "", "  ")
	if err := os.WriteFile(filepath.Join(s.snapshotsDir(), id+".json"), raw, 0o600); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "id": id, "label": label, "fileCount": len(files)})
}

func (s *Server) handleSnapshotRestore(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ID == "" {
		writeErr(w, http.StatusBadRequest, "snapshot id required")
		return
	}
	raw, err := os.ReadFile(filepath.Join(s.snapshotsDir(), filepath.Base(req.ID)+".json"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "snapshot not found")
		return
	}
	var snap examSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	_ = s.sessions.Reset()
	if _, err := s.sessions.Start(snap.Session.BankID, snap.Session.Mode, snap.Session.Seed, snap.Session.PoolDigest, nil, snap.Session.QuestionIDs, snap.Session.Params, time.Duration(snap.Session.DurationSeconds)*time.Second); err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	for fp, content := range snap.Files {
		_ = s.diff.WriteFile(fp, content)
	}
	_ = s.diff.SnapshotBaseline()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "id": snap.ID, "bankId": snap.Session.BankID, "seed": snap.Session.Seed})
}

func (s *Server) handleSnapshotDelete(w http.ResponseWriter, r *http.Request) {
	id := filepath.Base(r.PathValue("id"))
	_ = os.Remove(filepath.Join(s.snapshotsDir(), id+".json"))
	w.WriteHeader(http.StatusNoContent)
}

// ---------- 7. Offline kubectl explain / Schema Explorer ----------

type schemaDoc struct {
	Resource   string   `json:"resource"`
	APIVersion string   `json:"apiVersion"`
	Kind       string   `json:"kind"`
	Summary    string   `json:"summary"`
	Fields     []string `json:"fields"`
	Example    string   `json:"example"`
}

func schemaCatalog() map[string]schemaDoc {
	return map[string]schemaDoc{
		"deployment": {Resource: "deployment", APIVersion: "apps/v1", Kind: "Deployment", Summary: "Declarative updates for stateless Pods and ReplicaSets.", Fields: []string{"spec.replicas (int32)", "spec.selector.matchLabels (map)", "spec.strategy.rollingUpdate.maxUnavailable", "spec.template.spec.containers[].image", "spec.template.spec.containers[].resources.limits.memory", "spec.template.spec.containers[].securityContext.runAsNonRoot"}, Example: "apiVersion: apps/v1\nkind: Deployment\nmetadata:\n  name: web\nspec:\n  replicas: 2\n  selector:\n    matchLabels:\n      app: web\n  template:\n    metadata:\n      labels:\n        app: web\n    spec:\n      containers:\n        - name: web\n          image: nginx:1.27-alpine"},
		"httproute": {Resource: "httproute", APIVersion: "gateway.networking.k8s.io/v1", Kind: "HTTPRoute", Summary: "Gateway API HTTP routing rules attached to a Gateway via parentRefs.", Fields: []string{"spec.parentRefs[].name (Gateway name)", "spec.parentRefs[].namespace", "spec.hostnames[]", "spec.rules[].matches[].path", "spec.rules[].backendRefs[].name", "spec.rules[].backendRefs[].port"}, Example: "apiVersion: gateway.networking.k8s.io/v1\nkind: HTTPRoute\nmetadata:\n  name: app-route\nspec:\n  parentRefs:\n    - name: prod-gw\n  rules:\n    - backendRefs:\n        - name: app-svc\n          port: 80"},
		"networkpolicy": {Resource: "networkpolicy", APIVersion: "networking.k8s.io/v1", Kind: "NetworkPolicy", Summary: "L3/L4 ingress and egress pod traffic firewall rules.", Fields: []string{"spec.podSelector.matchLabels", "spec.policyTypes (Ingress|Egress)", "spec.ingress[].from[].namespaceSelector", "spec.ingress[].ports[]", "spec.egress[].ports[] (UDP/53 for DNS)"}, Example: "apiVersion: networking.k8s.io/v1\nkind: NetworkPolicy\nmetadata:\n  name: allow-web\nspec:\n  podSelector:\n    matchLabels:\n      tier: backend\n  policyTypes: [Ingress]\n  ingress:\n    - ports:\n        - protocol: TCP\n          port: 8080"},
		"poddisruptionbudget": {Resource: "poddisruptionbudget", APIVersion: "policy/v1", Kind: "PodDisruptionBudget", Summary: "Protects voluntary evictions during node drains and cluster upgrades.", Fields: []string{"spec.minAvailable (int or %)", "spec.maxUnavailable (int or %)", "spec.selector.matchLabels"}, Example: "apiVersion: policy/v1\nkind: PodDisruptionBudget\nmetadata:\n  name: web-pdb\nspec:\n  minAvailable: 1\n  selector:\n    matchLabels:\n      app: web"},
		"statefulset": {Resource: "statefulset", APIVersion: "apps/v1", Kind: "StatefulSet", Summary: "Stable network identity and persistent storage for stateful databases.", Fields: []string{"spec.serviceName (headless Service)", "spec.replicas", "spec.volumeClaimTemplates[].spec.accessModes", "spec.volumeClaimTemplates[].spec.storageClassName"}, Example: "apiVersion: apps/v1\nkind: StatefulSet\nmetadata:\n  name: postgres\nspec:\n  serviceName: postgres-hl\n  replicas: 1"},
		"storageclass": {Resource: "storageclass", APIVersion: "storage.k8s.io/v1", Kind: "StorageClass", Summary: "Defines dynamic volume provisioning, reclaim policy, and binding mode.", Fields: []string{"provisioner (string)", "reclaimPolicy (Retain|Delete)", "volumeBindingMode (WaitForFirstConsumer|Immediate)", "allowVolumeExpansion (bool)"}, Example: "apiVersion: storage.k8s.io/v1\nkind: StorageClass\nmetadata:\n  name: fast-nvme\nprovisioner: kubernetes.io/no-provisioner\nreclaimPolicy: Retain\nvolumeBindingMode: WaitForFirstConsumer"},
		"role": {Resource: "role", APIVersion: "rbac.authorization.k8s.io/v1", Kind: "Role", Summary: "Namespaced RBAC permission rules granting least-privilege verbs.", Fields: []string{"rules[].apiGroups[]", "rules[].resources[]", "rules[].verbs[] (get|list|watch|create|update|patch|delete)"}, Example: "apiVersion: rbac.authorization.k8s.io/v1\nkind: Role\nmetadata:\n  name: reader\nrules:\n  - apiGroups: [\"apps\"]\n    resources: [\"deployments\"]\n    verbs: [\"get\", \"list\", \"watch\"]"},
		"resourcequota": {Resource: "resourcequota", APIVersion: "v1", Kind: "ResourceQuota", Summary: "Enforces aggregate CPU, memory, and object counts per namespace.", Fields: []string{"spec.hard.pods", "spec.hard.services", "spec.hard.secrets", "spec.hard[\"limits.memory\"]", "spec.hard[\"requests.cpu\"]"}, Example: "apiVersion: v1\nkind: ResourceQuota\nmetadata:\n  name: tenant-quota\nspec:\n  hard:\n    pods: \"20\"\n    limits.memory: 8Gi"},
		"hpa": {Resource: "hpa", APIVersion: "autoscaling/v2", Kind: "HorizontalPodAutoscaler", Summary: "Automatically scales workload replicas from CPU/memory/custom metrics.", Fields: []string{"spec.scaleTargetRef.{apiVersion,kind,name}", "spec.minReplicas", "spec.maxReplicas", "spec.metrics[].resource.target.averageUtilization"}, Example: "apiVersion: autoscaling/v2\nkind: HorizontalPodAutoscaler\nmetadata:\n  name: web-hpa\nspec:\n  scaleTargetRef:\n    apiVersion: apps/v1\n    kind: Deployment\n    name: web\n  minReplicas: 2\n  maxReplicas: 10"},
	}
}

func (s *Server) handleExplain(w http.ResponseWriter, r *http.Request) {
	cat := schemaCatalog()
	key := strings.ToLower(strings.TrimSpace(r.PathValue("resource")))
	if key == "" || key == "list" || key == "all" {
		keys := make([]string, 0, len(cat))
		items := make([]schemaDoc, 0, len(cat))
		for k, v := range cat {
			keys = append(keys, k)
			_ = v
		}
		sort.Strings(keys)
		for _, k := range keys {
			items = append(items, cat[k])
		}
		writeJSON(w, http.StatusOK, map[string]any{"resources": items})
		return
	}
	doc, ok := cat[key]
	if !ok {
		writeErr(w, http.StatusNotFound, "schema not found for "+key)
		return
	}
	writeJSON(w, http.StatusOK, doc)
}

// ---------- 8. Custom Bank Pack Importer (Validator-Backed) ----------

func (s *Server) handleBankImportPack(w http.ResponseWriter, r *http.Request) {
	var pack struct {
		Exam bank.Bank `json:"exam"`
	}
	if err := json.NewDecoder(r.Body).Decode(&pack); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid bank pack JSON: "+err.Error())
		return
	}
	if pack.Exam.ID == "" || len(pack.Exam.Questions) == 0 {
		writeErr(w, http.StatusBadRequest, "exam.id and non-empty exam.questions required")
		return
	}
	weightSum := 0
	for _, wt := range pack.Exam.DomainWeights {
		weightSum += wt
	}
	if weightSum != 100 {
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("domainWeights must sum to 100 (got %d)", weightSum))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"validated": true,
		"bankId":    pack.Exam.ID,
		"questions": len(pack.Exam.Questions),
		"message":   "Bank pack validated (place folder under KF_EXTRA_BANKS or banks/ and trigger /api/update/reload-banks to activate persistently).",
	})
}

// ---------- 9. Exportable Study Cards (Anki TSV / CSV) ----------

func (s *Server) handleSRSExport(w http.ResponseWriter, r *http.Request) {
	format := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("format")))
	if format == "" {
		format = "anki"
	}
	items := s.history.ComputeDueSRS(time.Now().UTC())
	if format == "csv" {
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="kube-forge-srs.csv"`)
		cw := csv.NewWriter(w)
		_ = cw.Write([]string{"Front", "Back", "Bank", "QuestionID", "Streak", "IntervalDays", "DueAt"})
		for _, it := range items {
			_ = cw.Write([]string{
				fmt.Sprintf("[%s] Review %s", it.BankID, it.QuestionID),
				fmt.Sprintf("Streak %d · Next interval %dd · Due %s", it.Streak, it.IntervalDays, it.DueAt.Format("2006-01-02")),
				it.BankID, it.QuestionID, fmt.Sprintf("%d", it.Streak), fmt.Sprintf("%d", it.IntervalDays), it.DueAt.Format(time.RFC3339),
			})
		}
		cw.Flush()
		return
	}
	w.Header().Set("Content-Type", "text/tab-separated-values; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="kube-forge-anki.tsv"`)
	for _, it := range items {
		front := fmt.Sprintf("kube-forge [%s] %s", it.BankID, it.QuestionID)
		back := fmt.Sprintf("Streak: %d | Interval: %dd | Due: %s", it.Streak, it.IntervalDays, it.DueAt.Format("2006-01-02"))
		_, _ = fmt.Fprintf(w, "%s\t%s\tkube-forge %s\n", front, back, it.BankID)
	}
}

// ---------- 10. Collaborative War-Room / Classroom Mode ----------

type warRoomEntry struct {
	Handle    string `json:"handle"`
	ScorePct  int    `json:"scorePct"`
	MTTRSec   int    `json:"mttrSec"`
	Submitted string `json:"submittedAt"`
}

type warRoom struct {
	Code        string         `json:"code"`
	Title       string         `json:"title"`
	BankID      string         `json:"bankId"`
	Seed        string         `json:"seed"`
	Fault       string         `json:"fault"`
	CreatedAt   string         `json:"createdAt"`
	Leaderboard []warRoomEntry `json:"leaderboard"`
}

func (s *Server) handleWarRoomCreate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title  string `json:"title"`
		BankID string `json:"bankId"`
		Fault  string `json:"fault"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	var rb [3]byte
	_, _ = rand.Read(rb[:])
	code := strings.ToUpper(hex.EncodeToString(rb[:]))
	if req.BankID == "" {
		req.BankID = "capstone-incidents"
	}
	if req.Fault == "" {
		req.Fault = "storm"
	}
	if req.Title == "" {
		req.Title = "SEV-1 War Room " + code
	}
	room := warRoom{
		Code:        code,
		Title:       req.Title,
		BankID:      req.BankID,
		Seed:        strings.ToLower(code),
		Fault:       req.Fault,
		CreatedAt:   time.Now().UTC().Format(time.RFC3339),
		Leaderboard: []warRoomEntry{},
	}
	s.upgradeMu.Lock()
	if s.warRooms == nil {
		s.warRooms = map[string]*warRoom{}
	}
	s.warRooms[code] = &room
	s.upgradeMu.Unlock()
	writeJSON(w, http.StatusOK, room)
}

func (s *Server) handleWarRoomGet(w http.ResponseWriter, r *http.Request) {
	code := strings.ToUpper(strings.TrimSpace(r.PathValue("code")))
	s.upgradeMu.RLock()
	room := s.warRooms[code]
	s.upgradeMu.RUnlock()
	if room == nil {
		writeErr(w, http.StatusNotFound, "war room not found")
		return
	}
	writeJSON(w, http.StatusOK, room)
}

func (s *Server) handleWarRoomSubmit(w http.ResponseWriter, r *http.Request) {
	code := strings.ToUpper(strings.TrimSpace(r.PathValue("code")))
	var req struct {
		Handle   string `json:"handle"`
		ScorePct int    `json:"scorePct"`
		MTTRSec  int    `json:"mttrSec"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Handle) == "" {
		writeErr(w, http.StatusBadRequest, "handle required")
		return
	}
	s.upgradeMu.Lock()
	room := s.warRooms[code]
	if room == nil {
		s.upgradeMu.Unlock()
		writeErr(w, http.StatusNotFound, "war room not found")
		return
	}
	room.Leaderboard = append(room.Leaderboard, warRoomEntry{
		Handle:    strings.TrimSpace(req.Handle),
		ScorePct:  req.ScorePct,
		MTTRSec:   req.MTTRSec,
		Submitted: time.Now().UTC().Format("15:04:05"),
	})
	sort.Slice(room.Leaderboard, func(i, j int) bool {
		if room.Leaderboard[i].ScorePct != room.Leaderboard[j].ScorePct {
			return room.Leaderboard[i].ScorePct > room.Leaderboard[j].ScorePct
		}
		return room.Leaderboard[i].MTTRSec < room.Leaderboard[j].MTTRSec
	})
	cp := *room
	s.upgradeMu.Unlock()
	writeJSON(w, http.StatusOK, cp)
}
