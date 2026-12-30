package bank

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"text/template"
	"time"
)

const (
	TypeHandsOn = "hands-on"
	TypeMCQ     = "mcq"

	TierQuick = "quick"
	TierCore  = "core"
	TierDeep  = "deep"

	RuntimeDir = "runtime"
	PrivateDir = "private"
)

// Bank represents a kube-forge v2 exam bank.
// Runtime assets live under <bankDir>/runtime/<qid>/ (safe for candidate containers).
// Answer keys, hints, solutions, and checks live under <bankDir>/private/<qid>/
// and are NEVER mounted into candidate containers.
type Bank struct {
	ID            string            `json:"id"`
	Title         string            `json:"title"`
	Certification string            `json:"certification"`
	Description   string            `json:"description,omitempty"`
	ExamType      string            `json:"examType"`
	Duration      time.Duration     `json:"-"`
	DurationRaw   string            `json:"duration"`
	MasteryRaw    string            `json:"masteryDuration,omitempty"`
	MasteryDur    time.Duration     `json:"-"`
	PassingScore  int               `json:"passingScore"`
	K8sVersion    string            `json:"kubernetesVersion,omitempty"`
	ExamLength    int               `json:"examLength,omitempty"`
	DomainWeights map[string]int    `json:"domainWeights,omitempty"`
	DifficultyMix map[string]int    `json:"difficultyMix,omitempty"`
	Environment   Environment       `json:"environment"`
	Questions     []Question        `json:"questions"`
	Dir           string            `json:"-"`
	Metadata      map[string]string `json:"metadata,omitempty"`
}

type Environment struct {
	Provider       string   `json:"provider"` // k3s | kind
	Nodes          int      `json:"nodes"`
	Addons         []string `json:"addons,omitempty"` // gateway-api, security-lab, falco, trivy
	AllowedDomains []string `json:"allowedDomains,omitempty"`
	DeniedDomains  []string `json:"deniedDomains,omitempty"`
}

// ParamSpec defines a randomized variable rendered deterministically per attempt seed.
type ParamSpec struct {
	Type    string   `json:"type"` // choice | int | slug
	Choices []string `json:"choices,omitempty"`
	Min     int      `json:"min,omitempty"`
	Max     int      `json:"max,omitempty"`
	Prefix  string   `json:"prefix,omitempty"`
}

type Question struct {
	ID            string               `json:"id"`
	Title         string               `json:"title"`
	Domain        string               `json:"domain"`
	Difficulty    string               `json:"difficulty,omitempty"` // quick | core | deep
	Weight        int                  `json:"weight"`
	TargetSeconds int                  `json:"targetSeconds,omitempty"`
	Params        map[string]ParamSpec `json:"params,omitempty"`
	Docs          []DocLink            `json:"docs,omitempty"`
	// MCQ fields (answer key lives strictly server-side).
	Options []string `json:"options,omitempty"`
	Correct []int    `json:"correct,omitempty"`
	Multi   bool     `json:"multi,omitempty"`
}

type DocLink struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

// CheckSpec is a declarative grading assertion inside private/<qid>/checks.json.
type CheckSpec struct {
	ID              string            `json:"id"`
	Desc            string            `json:"desc"`
	Points          int               `json:"points"`
	Kind            string            `json:"kind"` // k8s_exists | k8s_jsonpath | k8s_replicas_ready | k8s_rbac | k8s_gateway_route | k8s_psa_enforced | k8s_netpol_exists | k8s_container_security | k8s_service_endpoints | file_contains | regex_match | json_key | yaml_key | ini_value | systemd_directive | command_exit | tcp_listen | http_status | script
	Namespace       string            `json:"namespace,omitempty"`
	Resource        string            `json:"resource,omitempty"` // e.g. deployment/web
	JSONPath        string            `json:"jsonpath,omitempty"`
	Key             string            `json:"key,omitempty"`
	Section         string            `json:"section,omitempty"`
	Regex           string            `json:"regex,omitempty"`
	Command         string            `json:"command,omitempty"`
	Expect          string            `json:"expect,omitempty"`
	Port            int               `json:"port,omitempty"`
	Equals          string            `json:"equals,omitempty"`
	Contains        string            `json:"contains,omitempty"`
	Absent          bool              `json:"absent,omitempty"`
	MinLines        int               `json:"minLines,omitempty"`
	Verb            string            `json:"verb,omitempty"`
	As              string            `json:"as,omitempty"` // ServiceAccount/User
	ExpectedAllowed *bool             `json:"expectedAllowed,omitempty"`
	Path            string            `json:"path,omitempty"`
	URL             string            `json:"url,omitempty"`
	Status          int               `json:"status,omitempty"`
	Script          string            `json:"script,omitempty"`
	Why             string            `json:"why,omitempty"`
	Params          map[string]string `json:"-"`
}

type Catalog struct {
	Banks []Bank `json:"banks"`
}

// LoadBank loads <bankDir>/exam.json and validates core invariants.
func LoadBank(bankDir string) (*Bank, error) {
	path := filepath.Join(bankDir, "exam.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("bank: read %s: %w", path, err)
	}
	var b Bank
	if err := json.Unmarshal(raw, &b); err != nil {
		return nil, fmt.Errorf("bank: parse %s: %w", path, err)
	}
	if b.ID == "" {
		b.ID = filepath.Base(bankDir)
	}
	if b.ExamType == "" {
		b.ExamType = TypeHandsOn
	}
	if b.ExamType != TypeHandsOn && b.ExamType != TypeMCQ {
		return nil, fmt.Errorf("bank %s: invalid examType %q", b.ID, b.ExamType)
	}
	dur, err := time.ParseDuration(b.DurationRaw)
	if err != nil {
		return nil, fmt.Errorf("bank %s: invalid duration %q: %w", b.ID, b.DurationRaw, err)
	}
	b.Duration = dur
	if b.MasteryRaw != "" {
		md, err := time.ParseDuration(b.MasteryRaw)
		if err != nil {
			return nil, fmt.Errorf("bank %s: invalid masteryDuration %q: %w", b.ID, b.MasteryRaw, err)
		}
		b.MasteryDur = md
	} else {
		b.MasteryDur = dur / 2
	}
	if b.Environment.Provider == "" {
		b.Environment.Provider = "k3s"
	}
	if b.Environment.Nodes <= 0 {
		if b.Environment.Provider == "k3s" {
			b.Environment.Nodes = 1
		} else {
			b.Environment.Nodes = 2
		}
	}
	b.Dir = bankDir
	return &b, nil
}

// LoadCatalog discovers all exam banks inside rootDir.
func LoadCatalog(rootDir string) ([]*Bank, error) {
	entries, err := os.ReadDir(rootDir)
	if err != nil {
		return nil, fmt.Errorf("bank: read catalog %s: %w", rootDir, err)
	}
	var out []*Bank
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), "_") || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		dir := filepath.Join(rootDir, e.Name())
		if _, err := os.Stat(filepath.Join(dir, "exam.json")); err != nil {
			continue
		}
		b, err := LoadBank(dir)
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (b *Bank) FindQuestion(qid string) (Question, bool) {
	for _, q := range b.Questions {
		if q.ID == qid {
			return q, true
		}
	}
	return Question{}, false
}

// RuntimePath returns the path safe to mount inside candidate containers.
func (b *Bank) RuntimePath(qid string, elem ...string) string {
	parts := append([]string{b.Dir, RuntimeDir, qid}, elem...)
	return filepath.Join(parts...)
}

// PrivatePath returns the server-only path holding solutions, hints, and checks.
func (b *Bank) PrivatePath(qid string, elem ...string) string {
	parts := append([]string{b.Dir, PrivateDir, qid}, elem...)
	return filepath.Join(parts...)
}

// PoolDigest fingerprints question IDs + domains so replayed seeds can detect pool drift.
func (b *Bank) PoolDigest() string {
	h := sha256.New()
	for _, q := range b.Questions {
		fmt.Fprintf(h, "%s:%s\n", q.ID, q.Domain)
	}
	return hex.EncodeToString(h.Sum(nil))[:12]
}

// ResolveParams deterministically instantiates parameterized template values for a question
// from (seed, questionID). Same seed + question always produces identical values.
func ResolveParams(seed string, q Question) map[string]string {
	out := make(map[string]string, len(q.Params))
	keys := make([]string, 0, len(q.Params))
	for k := range q.Params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		spec := q.Params[k]
		sum := sha256.Sum256([]byte(seed + "\x00" + q.ID + "\x00" + k))
		n := binary.BigEndian.Uint64(sum[:8])
		switch spec.Type {
		case "choice":
			if len(spec.Choices) > 0 {
				out[k] = spec.Choices[n%uint64(len(spec.Choices))]
			}
		case "int":
			span := spec.Max - spec.Min + 1
			if span <= 0 {
				out[k] = fmt.Sprintf("%d", spec.Min)
			} else {
				out[k] = fmt.Sprintf("%d", spec.Min+int(n%uint64(span)))
			}
		case "slug":
			suffix := hex.EncodeToString(sum[8:10])
			if spec.Prefix != "" {
				out[k] = spec.Prefix + "-" + suffix
			} else {
				out[k] = "item-" + suffix
			}
		default:
			if len(spec.Choices) > 0 {
				out[k] = spec.Choices[n%uint64(len(spec.Choices))]
			}
		}
	}
	return out
}

// RenderText applies text/template interpolation using the resolved parameter map.
func RenderText(src string, params map[string]string) (string, error) {
	if len(params) == 0 || !strings.Contains(src, "{{") {
		return src, nil
	}
	tpl, err := template.New("q").Option("missingkey=zero").Parse(src)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, params); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// ReadQuestionMarkdown reads and renders private or runtime question markdown.
func (b *Bank) ReadQuestionMarkdown(qid string, params map[string]string) (string, error) {
	// Question prompt is public (runtime/); fallback to private/ for MCQ-only banks.
	p := b.RuntimePath(qid, "question.md")
	raw, err := os.ReadFile(p)
	if err != nil {
		p = b.PrivatePath(qid, "question.md")
		raw, err = os.ReadFile(p)
		if err != nil {
			return "", err
		}
	}
	return RenderText(string(raw), params)
}

// ReadSolution reads and renders private/<qid>/solution.md.
func (b *Bank) ReadSolution(qid string, params map[string]string) (string, error) {
	raw, err := os.ReadFile(b.PrivatePath(qid, "solution.md"))
	if err != nil {
		return "", err
	}
	return RenderText(string(raw), params)
}

// ReadHints splits private/<qid>/hints.md on "\n---\n" into ordered hint tiers.
func (b *Bank) ReadHints(qid string, params map[string]string) ([]string, error) {
	raw, err := os.ReadFile(b.PrivatePath(qid, "hints.md"))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	rendered, err := RenderText(string(raw), params)
	if err != nil {
		return nil, err
	}
	parts := strings.Split(strings.ReplaceAll(rendered, "\r\n", "\n"), "\n---\n")
	var out []string
	for _, p := range parts {
		t := strings.TrimSpace(p)
		if t != "" {
			out = append(out, t)
		}
	}
	return out, nil
}

// ReadChecks loads and parameter-renders private/<qid>/checks.json.
func (b *Bank) ReadChecks(qid string, params map[string]string) ([]CheckSpec, error) {
	raw, err := os.ReadFile(b.PrivatePath(qid, "checks.json"))
	if err != nil {
		return nil, err
	}
	rendered, err := RenderText(string(raw), params)
	if err != nil {
		return nil, err
	}
	var checks []CheckSpec
	if err := json.Unmarshal([]byte(rendered), &checks); err != nil {
		return nil, fmt.Errorf("bank %s/%s: parse checks.json: %w", b.ID, qid, err)
	}
	for i := range checks {
		checks[i].Params = params
	}
	return checks, nil
}

// ReadTips reads optional bank-level tips.md.
func (b *Bank) ReadTips() (string, bool) {
	raw, err := os.ReadFile(filepath.Join(b.Dir, "tips.md"))
	if err != nil {
		return "", false
	}
	return string(raw), true
}

// HasTips reports whether tips.md exists.
func (b *Bank) HasTips() bool {
	_, err := os.Stat(filepath.Join(b.Dir, "tips.md"))
	return err == nil
}
