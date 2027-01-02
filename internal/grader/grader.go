package grader

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"time"

	"kube-forge/internal/bank"
)

// Runner executes commands inside the target cluster workstation (local, kubectl, or SSH).
type Runner interface {
	Run(ctx context.Context, cmd string, args ...string) (stdout string, stderr string, exitCode int, err error)
}

type LocalRunner struct {
	Kubeconfig string
	Env        []string
}

func (r LocalRunner) Run(ctx context.Context, cmd string, args ...string) (string, string, int, error) {
	c := exec.CommandContext(ctx, cmd, args...)
	env := os.Environ()
	if r.Kubeconfig != "" {
		env = append(env, "KUBECONFIG="+r.Kubeconfig)
	}
	c.Env = append(env, r.Env...)
	var out, errb bytes.Buffer
	c.Stdout = &out
	c.Stderr = &errb
	err := c.Run()
	if err == nil {
		return out.String(), errb.String(), 0, nil
	}
	if ee, ok := err.(*exec.ExitError); ok {
		return out.String(), errb.String(), ee.ExitCode(), nil
	}
	return out.String(), errb.String(), -1, err
}

type CheckResult struct {
	ID      string `json:"id"`
	Desc    string `json:"desc"`
	Kind    string `json:"kind"`
	Points  int    `json:"points"`
	Earned  int    `json:"earned"`
	Passed  bool   `json:"passed"`
	Message string `json:"message"`
	Actual  string `json:"actual,omitempty"`
	Expect  string `json:"expect,omitempty"`
	Why     string `json:"why,omitempty"`
}

type QuestionResult struct {
	ID               string        `json:"id"`
	Title            string        `json:"title"`
	Domain           string        `json:"domain"`
	Difficulty       string        `json:"difficulty,omitempty"`
	Earned           int           `json:"earned"`
	Total            int           `json:"total"`
	Verdict          string        `json:"verdict"` // correct | partial | failed
	TimeSpentSeconds int           `json:"timeSpentSeconds,omitempty"`
	TargetSeconds    int           `json:"targetSeconds,omitempty"`
	Checks           []CheckResult `json:"checks,omitempty"`
	// MCQ fields
	Selected []int    `json:"selected,omitempty"`
	Correct  []int    `json:"correct,omitempty"`
	Options  []string `json:"options,omitempty"`
	Multi    bool     `json:"multi,omitempty"`
	Solution string   `json:"solution,omitempty"`
}

type DomainResult struct {
	Domain        string  `json:"domain"`
	Earned        int     `json:"earned"`
	Total         int     `json:"total"`
	WeightPct     float64 `json:"weightPct"`
	QuestionCount int     `json:"questionCount"`
}

type LevelResult struct {
	Level         string `json:"level"`
	Earned        int    `json:"earned"`
	Total         int    `json:"total"`
	QuestionCount int    `json:"questionCount"`
}

type Results struct {
	BankID          string           `json:"bankId"`
	Certification   string           `json:"certification"`
	Mode            string           `json:"mode"`
	Seed            string           `json:"seed"`
	GradedAt        time.Time        `json:"gradedAt"`
	DurationSeconds int              `json:"durationSeconds"`
	ElapsedSeconds  int              `json:"elapsedSeconds"`
	Earned          int              `json:"earned"`
	Total           int              `json:"total"`
	Percent         int              `json:"percent"`
	PointsPercent   int              `json:"pointsPercent"`
	PassingScore    int              `json:"passingScore"`
	Passed          bool             `json:"passed"`
	DurationMs      int64            `json:"durationMs"`
	Questions       []QuestionResult `json:"questions"`
	Domains         []DomainResult   `json:"domains"`
	Levels          []LevelResult    `json:"levels,omitempty"`
}

type Options struct {
	Workers      int
	CheckTimeout time.Duration
	Runner       Runner
	Params       map[string]map[string]string
	Answers      map[string][]int
	TimeSpent    map[string]int
	Mode         string
	Seed         string
	DurationSec  int
	ElapsedSec   int
}

// Grade executes hands-on checks in parallel across a bounded worker pool,
// or evaluates MCQ selections directly against private server-side keys.
func Grade(ctx context.Context, b *bank.Bank, qids []string, opts Options) *Results {
	start := time.Now()
	if opts.Workers <= 0 {
		opts.Workers = 4
	}
	if opts.CheckTimeout <= 0 {
		opts.CheckTimeout = 20 * time.Second
	}
	if opts.Runner == nil {
		opts.Runner = LocalRunner{}
	}

	res := &Results{
		BankID:          b.ID,
		Certification:   b.Certification,
		Mode:            opts.Mode,
		Seed:            opts.Seed,
		GradedAt:        start.UTC(),
		DurationSeconds: opts.DurationSec,
		ElapsedSeconds:  opts.ElapsedSec,
		PassingScore:    b.PassingScore,
		Questions:       make([]QuestionResult, len(qids)),
	}

	if b.ExamType == bank.TypeMCQ {
		for i, qid := range qids {
			q, ok := b.FindQuestion(qid)
			if !ok {
				continue
			}
			pm := opts.Params[qid]
			sel := slices.Clone(opts.Answers[qid])
			slices.Sort(sel)
			cor := slices.Clone(q.Correct)
			slices.Sort(cor)
			pts := q.Weight
			if pts <= 0 {
				pts = 1
			}
			earned := 0
			verdict := "failed"
			if slices.Equal(sel, cor) {
				earned = pts
				verdict = "correct"
			}
			sol, _ := b.ReadSolution(qid, pm)
			res.Questions[i] = QuestionResult{
				ID:               q.ID,
				Title:            q.Title,
				Domain:           q.Domain,
				Difficulty:       q.Difficulty,
				Earned:           earned,
				Total:            pts,
				Verdict:          verdict,
				TimeSpentSeconds: opts.TimeSpent[q.ID],
				TargetSeconds:    q.TargetSeconds,
				Selected:         sel,
				Correct:          cor,
				Options:          q.Options,
				Multi:            q.Multi,
				Solution:         sol,
			}
		}
		finalize(res, b)
		res.DurationMs = time.Since(start).Milliseconds()
		return res
	}

	// Parallel worker pool for hands-on questions.
	type workItem struct {
		idx int
		qid string
	}
	jobs := make(chan workItem, len(qids))
	for i, qid := range qids {
		jobs <- workItem{idx: i, qid: qid}
	}
	close(jobs)

	workers := opts.Workers
	if workers > len(qids) && len(qids) > 0 {
		workers = len(qids)
	}
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for item := range jobs {
				q, ok := b.FindQuestion(item.qid)
				if !ok {
					continue
				}
				pm := opts.Params[item.qid]
				res.Questions[item.idx] = gradeQuestion(ctx, b, q, pm, opts)
			}
		}()
	}
	wg.Wait()

	finalize(res, b)
	res.DurationMs = time.Since(start).Milliseconds()
	return res
}

func gradeQuestion(ctx context.Context, b *bank.Bank, q bank.Question, params map[string]string, opts Options) QuestionResult {
	sol, _ := b.ReadSolution(q.ID, params)
	qr := QuestionResult{
		ID:               q.ID,
		Title:            q.Title,
		Domain:           q.Domain,
		Difficulty:       q.Difficulty,
		TimeSpentSeconds: opts.TimeSpent[q.ID],
		TargetSeconds:    q.TargetSeconds,
		Solution:         sol,
	}
	checks, err := b.ReadChecks(q.ID, params)
	if err != nil {
		qr.Checks = []CheckResult{{
			ID:      "load",
			Desc:    "load checks.json",
			Kind:    "error",
			Points:  max(q.Weight, 1),
			Message: err.Error(),
		}}
		qr.Total = max(q.Weight, 1)
		qr.Verdict = "failed"
		return qr
	}
	for _, c := range checks {
		cctx, cancel := context.WithTimeout(ctx, opts.CheckTimeout)
		cr := RunCheck(cctx, b, q.ID, c, opts.Runner)
		cancel()
		qr.Checks = append(qr.Checks, cr)
		qr.Total += cr.Points
		qr.Earned += cr.Earned
	}
	switch {
	case qr.Total > 0 && qr.Earned >= qr.Total:
		qr.Verdict = "correct"
	case qr.Earned > 0:
		qr.Verdict = "partial"
	default:
		qr.Verdict = "failed"
	}
	return qr
}

// RunCheck evaluates one declarative CheckSpec (or script fallback) without exposing private files.
func RunCheck(ctx context.Context, b *bank.Bank, qid string, c bank.CheckSpec, r Runner) CheckResult {
	cr := CheckResult{ID: c.ID, Desc: c.Desc, Kind: c.Kind, Points: c.Points, Why: c.Why}
	nsArgs := func() []string {
		if c.Namespace != "" {
			return []string{"-n", c.Namespace}
		}
		return nil
	}

	switch c.Kind {
	case "k8s_exists":
		args := append([]string{"get", c.Resource}, nsArgs()...)
		args = append(args, "-o", "name")
		out, errb, code, err := r.Run(ctx, "kubectl", args...)
		exists := err == nil && code == 0
		if c.Absent {
			cr.Expect = "absent:" + c.Resource
			if !exists {
				cr.Passed = true
				cr.Earned = c.Points
				cr.Message = "resource absent as expected"
			} else {
				cr.Actual = strings.TrimSpace(out)
				cr.Message = fmt.Sprintf("resource %s still exists", c.Resource)
			}
			return cr
		}
		if !exists {
			cr.Message = firstNonEmpty(strings.TrimSpace(errb), "resource not found")
			cr.Expect = c.Resource
			return cr
		}
		cr.Passed = true
		cr.Earned = c.Points
		cr.Actual = strings.TrimSpace(out)
		cr.Message = "exists"

	case "k8s_jsonpath":
		args := append([]string{"get", c.Resource}, nsArgs()...)
		args = append(args, "-o", "jsonpath="+c.JSONPath)
		out, errb, code, err := r.Run(ctx, "kubectl", args...)
		if err != nil || code != 0 {
			cr.Message = firstNonEmpty(strings.TrimSpace(errb), "failed to read resource")
			cr.Expect = firstNonEmpty(c.Equals, c.Contains)
			return cr
		}
		actual := strings.TrimSpace(out)
		cr.Actual = actual
		if c.Absent {
			if c.Equals != "" {
				cr.Expect = "not " + c.Equals
				if actual != c.Equals {
					cr.Passed = true
					cr.Earned = c.Points
					cr.Message = "drifted value removed"
				} else {
					cr.Message = fmt.Sprintf("still equals %q", c.Equals)
				}
			} else if c.Contains != "" {
				cr.Expect = "not containing " + c.Contains
				if !strings.Contains(actual, c.Contains) {
					cr.Passed = true
					cr.Earned = c.Points
					cr.Message = "forbidden value absent"
				} else {
					cr.Message = fmt.Sprintf("%q still contains %q", actual, c.Contains)
				}
			} else {
				cr.Expect = "empty"
				if actual == "" {
					cr.Passed = true
					cr.Earned = c.Points
					cr.Message = "field absent"
				} else {
					cr.Message = fmt.Sprintf("expected empty, got %q", actual)
				}
			}
			return cr
		}
		if c.Equals != "" {
			cr.Expect = c.Equals
			if actual == c.Equals {
				cr.Passed = true
				cr.Earned = c.Points
				cr.Message = "matched"
			} else {
				cr.Message = fmt.Sprintf("got %q, want %q", actual, c.Equals)
			}
		} else if c.Contains != "" {
			cr.Expect = c.Contains
			if strings.Contains(actual, c.Contains) {
				cr.Passed = true
				cr.Earned = c.Points
				cr.Message = "contains expected value"
			} else {
				cr.Message = fmt.Sprintf("%q does not contain %q", actual, c.Contains)
			}
		}

	case "k8s_replicas_ready":
		args := append([]string{"get", c.Resource}, nsArgs()...)
		args = append(args, "-o", "json")
		out, errb, code, err := r.Run(ctx, "kubectl", args...)
		if err != nil || code != 0 {
			cr.Message = firstNonEmpty(strings.TrimSpace(errb), "deployment not found")
			return cr
		}
		var dep struct {
			Spec struct {
				Replicas int `json:"replicas"`
			} `json:"spec"`
			Status struct {
				ReadyReplicas int `json:"readyReplicas"`
			} `json:"status"`
		}
		if err := json.Unmarshal([]byte(out), &dep); err != nil {
			cr.Message = "invalid JSON from kubectl"
			return cr
		}
		cr.Actual = fmt.Sprintf("%d/%d", dep.Status.ReadyReplicas, dep.Spec.Replicas)
		cr.Expect = c.Equals
		if dep.Spec.Replicas > 0 && dep.Status.ReadyReplicas == dep.Spec.Replicas && (c.Equals == "" || fmt.Sprintf("%d", dep.Status.ReadyReplicas) == c.Equals) {
			cr.Passed = true
			cr.Earned = c.Points
			cr.Message = "all replicas ready"
		} else {
			cr.Message = fmt.Sprintf("ready replicas %d/%d", dep.Status.ReadyReplicas, dep.Spec.Replicas)
		}

	case "k8s_rbac":
		args := []string{"auth", "can-i", c.Verb}
		if idx := strings.Index(c.Resource, "/"); idx > 0 {
			args = append(args, c.Resource[:idx], "--subresource="+c.Resource[idx+1:])
		} else {
			args = append(args, c.Resource)
		}
		if c.Namespace != "" {
			args = append(args, "-n", c.Namespace)
		}
		if c.As != "" {
			args = append(args, "--as="+c.As)
		}
		out, _, _, err := r.Run(ctx, "kubectl", args...)
		if err != nil {
			cr.Message = err.Error()
			return cr
		}
		allowed := strings.TrimSpace(out) == "yes"
		want := true
		if c.ExpectedAllowed != nil {
			want = *c.ExpectedAllowed
		}
		cr.Actual = fmt.Sprintf("%v", allowed)
		cr.Expect = fmt.Sprintf("%v", want)
		if allowed == want {
			cr.Passed = true
			cr.Earned = c.Points
			cr.Message = "RBAC decision matched"
		} else {
			cr.Message = fmt.Sprintf("can-i returned %v, want %v", allowed, want)
		}

	case "k8s_psa_enforced":
		args := []string{"get", "namespace", c.Namespace, "-o", "jsonpath={.metadata.labels.pod-security\\.kubernetes\\.io/enforce}"}
		out, errb, code, err := r.Run(ctx, "kubectl", args...)
		if err != nil || code != 0 {
			cr.Message = firstNonEmpty(strings.TrimSpace(errb), "namespace not found")
			return cr
		}
		actual := strings.TrimSpace(out)
		cr.Actual = actual
		cr.Expect = c.Equals
		if actual == c.Equals {
			cr.Passed = true
			cr.Earned = c.Points
			cr.Message = "Pod Security Admission level enforced"
		} else {
			cr.Message = fmt.Sprintf("PSA enforce=%q, want %q", actual, c.Equals)
		}

	case "k8s_gateway_route":
		args := append([]string{"get", "httproute", c.Resource}, nsArgs()...)
		args = append(args, "-o", "json")
		out, errb, code, err := r.Run(ctx, "kubectl", args...)
		if err != nil || code != 0 {
			cr.Message = firstNonEmpty(strings.TrimSpace(errb), "HTTPRoute not found")
			return cr
		}
		var route struct {
			Spec struct {
				ParentRefs []struct {
					Name string `json:"name"`
				} `json:"parentRefs"`
			} `json:"spec"`
		}
		if err := json.Unmarshal([]byte(out), &route); err != nil {
			cr.Message = "invalid HTTPRoute JSON"
			return cr
		}
		for _, pr := range route.Spec.ParentRefs {
			if c.Equals == "" || pr.Name == c.Equals {
				cr.Passed = true
				cr.Earned = c.Points
				cr.Actual = pr.Name
				cr.Expect = c.Equals
				cr.Message = "HTTPRoute attached to Gateway"
				return cr
			}
		}
		cr.Expect = c.Equals
		cr.Message = "HTTPRoute missing expected parentRef Gateway"

	case "k8s_netpol_exists":
		res := c.Resource
		if !strings.Contains(res, "/") {
			res = "networkpolicy/" + res
		}
		args := append([]string{"get", res}, nsArgs()...)
		args = append(args, "-o", "json")
		out, errb, code, err := r.Run(ctx, "kubectl", args...)
		if err != nil || code != 0 {
			cr.Message = firstNonEmpty(strings.TrimSpace(errb), "NetworkPolicy not found")
			return cr
		}
		if c.Contains == "" {
			cr.Passed = true
			cr.Earned = c.Points
			cr.Message = "NetworkPolicy exists"
			return cr
		}
		var np struct {
			Spec struct {
				PolicyTypes []string `json:"policyTypes"`
			} `json:"spec"`
		}
		if err := json.Unmarshal([]byte(out), &np); err != nil {
			cr.Message = "invalid NetworkPolicy JSON"
			return cr
		}
		cr.Actual = strings.Join(np.Spec.PolicyTypes, ",")
		cr.Expect = c.Contains
		for _, pt := range np.Spec.PolicyTypes {
			if strings.EqualFold(pt, c.Contains) {
				cr.Passed = true
				cr.Earned = c.Points
				cr.Message = "NetworkPolicy enforces " + c.Contains
				return cr
			}
		}
		cr.Message = fmt.Sprintf("policyTypes=%q missing %q", cr.Actual, c.Contains)

	case "k8s_container_security":
		args := append([]string{"get", c.Resource}, nsArgs()...)
		args = append(args, "-o", "json")
		out, errb, code, err := r.Run(ctx, "kubectl", args...)
		if err != nil || code != 0 {
			cr.Message = firstNonEmpty(strings.TrimSpace(errb), "workload not found")
			return cr
		}
		var obj struct {
			Spec struct {
				SecurityContext struct {
					RunAsNonRoot *bool `json:"runAsNonRoot"`
				} `json:"securityContext"`
				Containers []struct {
					SecurityContext struct {
						RunAsNonRoot             *bool `json:"runAsNonRoot"`
						ReadOnlyRootFilesystem   *bool `json:"readOnlyRootFilesystem"`
						AllowPrivilegeEscalation *bool `json:"allowPrivilegeEscalation"`
					} `json:"securityContext"`
				} `json:"containers"`
				Template struct {
					Spec struct {
						SecurityContext struct {
							RunAsNonRoot *bool `json:"runAsNonRoot"`
						} `json:"securityContext"`
						Containers []struct {
							SecurityContext struct {
								RunAsNonRoot             *bool `json:"runAsNonRoot"`
								ReadOnlyRootFilesystem   *bool `json:"readOnlyRootFilesystem"`
								AllowPrivilegeEscalation *bool `json:"allowPrivilegeEscalation"`
							} `json:"securityContext"`
						} `json:"containers"`
					} `json:"spec"`
				} `json:"template"`
			} `json:"spec"`
		}
		if err := json.Unmarshal([]byte(out), &obj); err != nil {
			cr.Message = "invalid workload JSON"
			return cr
		}
		podNonRoot := obj.Spec.SecurityContext.RunAsNonRoot
		containers := obj.Spec.Containers
		if len(containers) == 0 && len(obj.Spec.Template.Spec.Containers) > 0 {
			podNonRoot = obj.Spec.Template.Spec.SecurityContext.RunAsNonRoot
			containers = obj.Spec.Template.Spec.Containers
		}
		if len(containers) == 0 {
			cr.Message = "no containers found"
			return cr
		}
		sc := containers[0].SecurityContext
		want := c.Contains
		cr.Expect = want
		switch want {
		case "runAsNonRoot":
			ok := (sc.RunAsNonRoot != nil && *sc.RunAsNonRoot) || (podNonRoot != nil && *podNonRoot)
			cr.Actual = fmt.Sprintf("%v", ok)
			if ok {
				cr.Passed = true
				cr.Earned = c.Points
				cr.Message = "runAsNonRoot enforced"
			} else {
				cr.Message = "runAsNonRoot is not true"
			}
		case "readOnlyRootFilesystem":
			ok := sc.ReadOnlyRootFilesystem != nil && *sc.ReadOnlyRootFilesystem
			cr.Actual = fmt.Sprintf("%v", ok)
			if ok {
				cr.Passed = true
				cr.Earned = c.Points
				cr.Message = "readOnlyRootFilesystem enforced"
			} else {
				cr.Message = "readOnlyRootFilesystem is not true"
			}
		case "noPrivilegeEscalation":
			ok := sc.AllowPrivilegeEscalation != nil && !*sc.AllowPrivilegeEscalation
			cr.Actual = fmt.Sprintf("%v", ok)
			if ok {
				cr.Passed = true
				cr.Earned = c.Points
				cr.Message = "allowPrivilegeEscalation=false enforced"
			} else {
				cr.Message = "allowPrivilegeEscalation is not false"
			}
		default:
			cr.Message = fmt.Sprintf("unknown security field %q", want)
		}

	case "k8s_service_endpoints":
		args := append([]string{"get", "endpoints", c.Resource}, nsArgs()...)
		args = append(args, "-o", "json")
		out, errb, code, err := r.Run(ctx, "kubectl", args...)
		if err != nil || code != 0 {
			cr.Message = firstNonEmpty(strings.TrimSpace(errb), "endpoints not found")
			return cr
		}
		var ep struct {
			Subsets []struct {
				Addresses []struct {
					IP string `json:"ip"`
				} `json:"addresses"`
			} `json:"subsets"`
		}
		if err := json.Unmarshal([]byte(out), &ep); err != nil {
			cr.Message = "invalid endpoints JSON"
			return cr
		}
		count := 0
		for _, ss := range ep.Subsets {
			count += len(ss.Addresses)
		}
		cr.Actual = fmt.Sprintf("%d", count)
		cr.Expect = firstNonEmpty(c.Equals, ">=1")
		if count > 0 && (c.Equals == "" || fmt.Sprintf("%d", count) == c.Equals) {
			cr.Passed = true
			cr.Earned = c.Points
			cr.Message = fmt.Sprintf("%d ready endpoint(s)", count)
		} else {
			cr.Message = fmt.Sprintf("found %d ready endpoint(s)", count)
		}

	case "file_contains":
		raw, err := os.ReadFile(resolveCheckPath(c.Path))
		if err != nil {
			cr.Message = err.Error()
			return cr
		}
		text := string(raw)
		if c.MinLines > 0 {
			lines := 0
			for _, ln := range strings.Split(strings.TrimRight(text, "\r\n"), "\n") {
				if strings.TrimSpace(ln) != "" {
					lines++
				}
			}
			if lines < c.MinLines {
				cr.Actual = fmt.Sprintf("%d lines", lines)
				cr.Expect = fmt.Sprintf(">= %d non-empty lines", c.MinLines)
				cr.Message = fmt.Sprintf("%s has only %d non-empty lines (need >= %d)", c.Path, lines, c.MinLines)
				return cr
			}
		}
		if c.Absent {
			cr.Expect = "absent: " + c.Contains
			if !strings.Contains(text, c.Contains) {
				cr.Passed = true
				cr.Earned = c.Points
				cr.Message = "forbidden/drifted content absent"
			} else {
				cr.Message = fmt.Sprintf("still contains %q in %s", c.Contains, c.Path)
			}
			return cr
		}
		cr.Expect = c.Contains
		if c.Contains == "" || strings.Contains(text, c.Contains) {
			cr.Passed = true
			cr.Earned = c.Points
			if c.MinLines > 0 && c.Contains == "" {
				cr.Message = "file structural line-count check passed"
			} else {
				cr.Message = "file contains expected content"
			}
		} else {
			cr.Message = fmt.Sprintf("missing %q in %s", c.Contains, c.Path)
		}

	case "http_status":
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.URL, nil)
		if err != nil {
			cr.Message = err.Error()
			return cr
		}
		client := &http.Client{Timeout: 5 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			cr.Message = err.Error()
			return cr
		}
		_ = resp.Body.Close()
		cr.Actual = fmt.Sprintf("%d", resp.StatusCode)
		cr.Expect = fmt.Sprintf("%d", c.Status)
		if resp.StatusCode == c.Status {
			cr.Passed = true
			cr.Earned = c.Points
			cr.Message = "HTTP status matched"
		} else {
			cr.Message = fmt.Sprintf("got HTTP %d, want %d", resp.StatusCode, c.Status)
		}

	case "script":
		// Script stays inside private/ on the server; piped via stdin so it is never copied to candidate disk.
		scriptPath := b.PrivatePath(qid, c.Script)
		raw, err := os.ReadFile(scriptPath)
		if err != nil {
			cr.Message = err.Error()
			return cr
		}
		rendered, err := bank.RenderText(string(raw), c.Params)
		if err != nil {
			cr.Message = err.Error()
			return cr
		}
		out, errb, code, err := r.Run(ctx, "bash", "-c", rendered)
		if err != nil {
			cr.Message = err.Error()
			return cr
		}
		cr.Actual = strings.TrimSpace(firstNonEmpty(out, errb))
		if code == 0 {
			cr.Passed = true
			cr.Earned = c.Points
			cr.Message = firstNonEmpty(cr.Actual, "passed")
		} else {
			cr.Message = firstNonEmpty(cr.Actual, fmt.Sprintf("exit %d", code))
		}

	default:
		if br, ok := runBehavioralCheck(ctx, c, r); ok {
			return br
		}
		cr.Message = fmt.Sprintf("unknown check kind %q", c.Kind)
	}
	return cr
}

func finalize(res *Results, b *bank.Bank) {
	domIdx := map[string]int{}
	res.Domains = nil
	res.Earned, res.Total = 0, 0

	byLvl := map[string]*LevelResult{}
	for _, q := range res.Questions {
		if q.ID == "" {
			continue
		}
		i, ok := domIdx[q.Domain]
		if !ok {
			i = len(res.Domains)
			domIdx[q.Domain] = i
			res.Domains = append(res.Domains, DomainResult{Domain: q.Domain})
		}
		res.Domains[i].Earned += q.Earned
		res.Domains[i].Total += q.Total
		res.Domains[i].QuestionCount++
		res.Earned += q.Earned
		res.Total += q.Total

		if q.Difficulty != "" {
			lr, ok := byLvl[q.Difficulty]
			if !ok {
				lr = &LevelResult{Level: q.Difficulty}
				byLvl[q.Difficulty] = lr
			}
			lr.Earned += q.Earned
			lr.Total += q.Total
			lr.QuestionCount++
		}
	}

	if res.Total > 0 {
		res.PointsPercent = res.Earned * 100 / res.Total
	}
	for _, tier := range []string{bank.TierQuick, bank.TierCore, bank.TierDeep} {
		if lr, ok := byLvl[tier]; ok {
			res.Levels = append(res.Levels, *lr)
		}
	}

	// Exact rational domain weighting (big.Rat).
	weights := make([]int, len(res.Domains))
	usePoints := false
	for i, d := range res.Domains {
		if w := b.DomainWeights[d.Domain]; w > 0 {
			weights[i] = w
		} else {
			usePoints = true
			break
		}
	}
	if usePoints {
		for i, d := range res.Domains {
			weights[i] = d.Total
		}
	}
	sumW := 0
	for _, w := range weights {
		sumW += w
	}
	if sumW > 0 {
		score := new(big.Rat)
		for i, d := range res.Domains {
			if weights[i] == 0 || d.Total == 0 {
				continue
			}
			share := big.NewRat(int64(weights[i])*100, int64(sumW))
			res.Domains[i].WeightPct, _ = share.Float64()
			score.Add(score, new(big.Rat).Mul(share, big.NewRat(int64(d.Earned), int64(d.Total))))
		}
		res.Percent = int(new(big.Int).Quo(score.Num(), score.Denom()).Int64())
	}
	res.Passed = res.Percent >= res.PassingScore
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
