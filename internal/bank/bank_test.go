package bank_test

import (
	"testing"

	"kube-forge/internal/bank"
)

func TestParameterizedDeterminismAndSplit(t *testing.T) {
	b, err := bank.LoadBank("../../banks/cka-lite")
	if err != nil {
		t.Fatalf("LoadBank failed: %v", err)
	}
	if len(b.Questions) != 16 {
		t.Fatalf("expected 16 questions, got %d", len(b.Questions))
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
	if err != nil || len(checks) != 4 {
		t.Fatalf("expected 4 declarative checks, got %d (err=%v)", len(checks), err)
	}
	if checks[0].Resource != "namespace/"+p1["namespace"] {
		t.Fatalf("check template not rendered: %q", checks[0].Resource)
	}
}
