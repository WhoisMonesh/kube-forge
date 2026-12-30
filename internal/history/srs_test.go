package history

import (
	"testing"
	"time"
)

func TestComputeDueSRS(t *testing.T) {
	s, _ := Open("")
	t0 := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	_, _ = s.Record(Attempt{BankID: "cka-lite", Date: t0, Passed: false, FailedIDs: []string{"q01", "q02"}})
	_, _ = s.Record(Attempt{BankID: "cka-lite", Date: t0.Add(24 * time.Hour), Passed: true, FailedIDs: []string{"q02"}})
	_, _ = s.Record(Attempt{BankID: "cka-lite", Date: t0.Add(48 * time.Hour), Passed: true})

	due := s.ComputeDueSRS(t0.Add(72 * time.Hour))
	if len(due) != 2 {
		t.Fatalf("expected 2 SRS items, got %d", len(due))
	}
	byID := map[string]SRSItem{}
	for _, it := range due {
		byID[it.QuestionID] = it
	}
	if byID["q01"].IntervalDays != 7 || byID["q01"].Streak != 2 {
		t.Fatalf("expected q01 streak=2 interval=7d, got %+v", byID["q01"])
	}
	if byID["q02"].IntervalDays != 3 || byID["q02"].Streak != 1 {
		t.Fatalf("expected q02 streak=1 interval=3d, got %+v", byID["q02"])
	}
}
