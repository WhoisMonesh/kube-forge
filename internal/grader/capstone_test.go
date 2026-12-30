package grader

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"kube-forge/internal/bank"
)

func TestAllCapstoneLabsThreePhase(t *testing.T) {
	bdir := filepath.Join("..", "..", "banks", "capstone-incidents")
	exRaw, err := os.ReadFile(filepath.Join(bdir, "exam.json"))
	if err != nil {
		t.Fatalf("read capstone exam.json: %v", err)
	}
	var ex struct {
		Questions []bank.Question `json:"questions"`
	}
	if err := json.Unmarshal(exRaw, &ex); err != nil {
		t.Fatalf("parse capstone exam.json: %v", err)
	}
	bashBlockRe := regexp.MustCompile("(?s)```bash\\n(.*?)\\n```")

	for _, q := range ex.Questions {
		q := q
		t.Run(q.ID, func(t *testing.T) {
			tmp := t.TempDir()
			params := bank.ResolveParams("a1b2c3", q)

			readRendered := func(rel string) string {
				raw, rErr := os.ReadFile(filepath.Join(bdir, rel))
				if rErr != nil {
					t.Fatalf("read %s: %v", rel, rErr)
				}
				rendered, rErr := bank.RenderText(string(raw), params)
				if rErr != nil {
					t.Fatalf("render %s: %v", rel, rErr)
				}
				return rendered
			}
			rewrite := func(s string) string {
				s = strings.ReplaceAll(s, "/opt/course", filepath.Join(tmp, "course"))
				s = strings.ReplaceAll(s, "/etc/kubernetes", filepath.Join(tmp, "etc_k8s"))
				s = strings.ReplaceAll(s, "/etc/systemd", filepath.Join(tmp, "etc_sys"))
				return s
			}

			setup := rewrite(readRendered(filepath.Join("runtime", q.ID, "setup.sh")))
			solMD := rewrite(readRendered(filepath.Join("private", q.ID, "solution.md")))
			checksRaw := readRendered(filepath.Join("private", q.ID, "checks.json"))

			var checks []bank.CheckSpec
			if err := json.Unmarshal([]byte(checksRaw), &checks); err != nil {
				t.Fatalf("parse checks.json: %v", err)
			}
			for i := range checks {
				checks[i].Path = rewrite(checks[i].Path)
			}

			if out, err := exec.Command("bash", "-euo", "pipefail", "-c", setup).CombinedOutput(); err != nil {
				t.Fatalf("setup.sh failed: %v\n%s", err, string(out))
			}

			r := LocalRunner{}
			runChecks := func() (int, int, []string) {
				earned, total := 0, 0
				var fails []string
				for _, c := range checks {
					cr, handled := runBehavioralCheck(context.Background(), c, r)
					if !handled {
						cr = RunCheck(context.Background(), nil, q.ID, c, r)
					}
					total += c.Points
					if cr.Passed {
						earned += c.Points
					} else {
						fails = append(fails, c.ID+": "+cr.Message+" (got="+cr.Actual+" want="+cr.Expect+")")
					}
				}
				return earned, total, fails
			}

			// Phase 1: pre-check MUST NOT already pass
			preE, tot, _ := runChecks()
			if preE == tot {
				t.Fatalf("PHASE 1 FAILED (FREE PASS): %d/%d", preE, tot)
			}

			// Phase 2: execute file-edit commands from solution.md
			m := bashBlockRe.FindStringSubmatch(solMD)
			if len(m) < 2 {
				t.Fatalf("no bash block in solution.md")
			}
			var lines []string
			for _, ln := range strings.Split(m[1], "\n") {
				tr := strings.TrimSpace(ln)
				if tr == "" || strings.HasPrefix(tr, "#") {
					continue
				}
				if strings.HasPrefix(tr, "kubectl ") || strings.HasPrefix(tr, "systemctl ") ||
					strings.HasPrefix(tr, "crictl ") || strings.HasPrefix(tr, "etcdctl ") ||
					strings.HasPrefix(tr, "helm ") || strings.HasPrefix(tr, "kustomize ") {
					continue
				}
				lines = append(lines, ln)
			}
			if out, err := exec.Command("bash", "-euo", "pipefail", "-c", strings.Join(lines, "\n")).CombinedOutput(); err != nil {
				t.Fatalf("solution.md failed: %v\n%s", err, string(out))
			}

			// Phase 3: post-check MUST pass 100%
			postE, tot, fails := runChecks()
			if postE != tot {
				t.Fatalf("PHASE 3 FAILED (%d/%d): %v", postE, tot, fails)
			}
		})
	}
}
