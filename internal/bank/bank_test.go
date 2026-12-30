package bank_test

import (
	"os"
	"strings"
	"testing"

	"kube-forge/internal/bank"
)

func TestParameterizedDeterminismAndSplit(t *testing.T) {
	b, err := bank.LoadBank("../../banks/cka-lite")
	if err != nil {
		t.Fatalf("LoadBank failed: %v", err)
	}
	if len(b.Questions) != 69 {
		t.Fatalf("expected 69 questions, got %d", len(b.Questions))
	}
	q := b.Questions[0]
	p1 := bank.ResolveParams("a1b2c3", q)
	p2 := bank.ResolveParams("a1b2c3", q)
	p3 := bank.ResolveParams("ffffff", q)

	if p1["namespace"] != p2["namespace"] || p1["role"] != p2["role"] {
		t.Fatalf("params not deterministic for identical seed: %v vs %v", p1, p2)
	}
	if p1["role"] == p3["role"] {
		t.Fatalf("expected different seeds to produce distinct slugs: %v vs %v", p1, p3)
	}

	md, err := b.ReadQuestionMarkdown(q.ID, p1)
	if err != nil {
		t.Fatalf("ReadQuestionMarkdown failed: %v", err)
	}
	if md == "" {
		t.Fatal("empty rendered markdown")
	}
	checks, err := b.ReadChecks(q.ID, p1)
	if err != nil || len(checks) != 6 {
		t.Fatalf("expected 6 declarative checks, got %d (err=%v)", len(checks), err)
	}
	if checks[0].Resource != "namespace/"+p1["namespace"] {
		t.Fatalf("check template not rendered: %q", checks[0].Resource)
	}
}

func TestAlternateSeedsNoUnresolvedTemplates(t *testing.T) {
	banks, err := bank.LoadCatalog("../../banks")
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range banks {
		if b.ExamType != bank.TypeHandsOn {
			continue
		}
		for _, q := range b.Questions {
			for _, seed := range []string{"a1b2c3", "deadbe"} {
				pm := bank.ResolveParams(seed, q)
				if md, err := b.ReadQuestionMarkdown(q.ID, pm); err != nil || strings.Contains(md, "{{.") {
					t.Fatalf("%s/%s seed=%s unresolved question.md (err=%v)", b.ID, q.ID, seed, err)
				}
				if hints, err := b.ReadHints(q.ID, pm); err != nil || len(hints) < 3 {
					t.Fatalf("%s/%s seed=%s expected >=3 hint tiers, got %d (err=%v)", b.ID, q.ID, seed, len(hints), err)
				}
				if sol, err := b.ReadSolution(q.ID, pm); err != nil || strings.Contains(sol, "{{.") {
					t.Fatalf("%s/%s seed=%s unresolved solution.md (err=%v)", b.ID, q.ID, seed, err)
				}
				if _, err := b.ReadChecks(q.ID, pm); err != nil {
					t.Fatalf("%s/%s seed=%s checks.json parse failed: %v", b.ID, q.ID, seed, err)
				}
				if rawSetup, err := os.ReadFile(b.RuntimePath(q.ID, "setup.sh")); err == nil {
					rendered, rErr := bank.RenderText(string(rawSetup), pm)
					if rErr != nil || strings.Contains(rendered, "{{.") {
						t.Fatalf("%s/%s seed=%s unresolved setup.sh (err=%v)", b.ID, q.ID, seed, rErr)
					}
				}
			}
		}
	}
}
