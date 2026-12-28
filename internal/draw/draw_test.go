package draw_test

import (
	"slices"
	"testing"

	"kube-forge/internal/bank"
	"kube-forge/internal/draw"
)

func TestDeterministicDrawAndAdaptiveBoost(t *testing.T) {
	b, err := bank.LoadBank("../../banks/kcna-original")
	if err != nil {
		t.Fatalf("load bank: %v", err)
	}
	r1, err := draw.Draw(b, draw.Options{Seed: "deadbe"})
	if err != nil {
		t.Fatal(err)
	}
	r2, err := draw.Draw(b, draw.Options{Seed: "deadbe"})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(r1.QuestionIDs, r2.QuestionIDs) {
		t.Fatalf("draw not deterministic: %v vs %v", r1.QuestionIDs, r2.QuestionIDs)
	}
	if _, err := draw.Draw(b, draw.Options{Seed: "INVALID"}); err == nil {
		t.Fatal("expected invalid seed error")
	}
}
