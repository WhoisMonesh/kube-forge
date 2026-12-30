package history

import (
	"testing"
	"time"
)

func TestComputeAnalyticsAndMergeImport(t *testing.T) {
	s, err := Open("")
	if err != nil {
		t.Fatal(err)
	}
	t0 := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	_, _ = s.Record(Attempt{
		ID: "a1", BankID: "cka-lite", Certification: "CKA", Mode: "exam", Seed: "111111",
		Date: t0, Percent: 58, PassingScore: 66, Passed: false,
		Domains: []DomainScore{{Domain: "Networking", Earned: 1, Total: 4}, {Domain: "Storage", Earned: 3, Total: 4}},
	})
	_, _ = s.Record(Attempt{
		ID: "a2", BankID: "cka-lite", Certification: "CKA", Mode: "exam", Seed: "222222",
		Date: t0.Add(time.Hour), Percent: 74, PassingScore: 66, Passed: true,
		Domains: []DomainScore{{Domain: "Networking", Earned: 3, Total: 4}, {Domain: "Storage", Earned: 4, Total: 4}},
	})
	_, _ = s.Record(Attempt{
		ID: "a3", BankID: "cka-lite", Certification: "CKA", Mode: "mastery", Seed: "333333",
		Date: t0.Add(2 * time.Hour), Percent: 82, PassingScore: 66, Passed: true,
		Domains: []DomainScore{{Domain: "Networking", Earned: 2, Total: 4}, {Domain: "Storage", Earned: 4, Total: 4}},
	})

	an := s.ComputeAnalytics(map[string]int{"cka-lite": 66})
	if an.TotalAttempts != 3 || an.PassRate != 66 || an.CurrentStreak != 2 || an.BestStreak != 2 {
		t.Fatalf("unexpected analytics summary: %+v", an)
	}
	if an.WeakestDomain != "Networking" || an.WeakestPct != 50 {
		t.Fatalf("expected Networking at 50%%, got %s (%d%%)", an.WeakestDomain, an.WeakestPct)
	}
	if len(an.ByBank) != 1 || !an.ByBank[0].Ready || an.ByBank[0].TrendDelta != 8 {
		t.Fatalf("unexpected bank readiness: %+v", an.ByBank)
	}

	added, err := s.MergeImport([]Attempt{{ID: "a2"}, {ID: "a4", BankID: "cks-lab", Percent: 70, Passed: true}})
	if err != nil || added != 1 {
		t.Fatalf("expected 1 added, got %d (err=%v)", added, err)
	}
	if wb := s.WeakBoost("cka-lite"); wb["Networking"] <= 0 {
		t.Fatalf("expected weak boost for Networking, got %+v", wb)
	}
}

func TestSprintExcludedFromAnalyticsButIncludedInSRS(t *testing.T) {
	s, err := Open("")
	if err != nil {
		t.Fatal(err)
	}
	t0 := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)
	_, _ = s.Record(Attempt{
		ID: "sp1", BankID: "capstone-incidents", Certification: "CAPSTONE", Mode: "sprint", Seed: "abcdef",
		Date: t0, Percent: 100, PassingScore: 70, Passed: true, FailedIDs: []string{"cap01"},
		Domains: []DomainScore{{Domain: "Traffic", Earned: 10, Total: 10}},
	})
	an := s.ComputeAnalytics(map[string]int{"capstone-incidents": 70})
	if an.TotalAttempts != 0 || len(an.ByBank) != 0 {
		t.Fatalf("sprint attempt should not unlock bank readiness: %+v", an)
	}
	srs := s.ComputeDueSRS(t0.Add(48 * time.Hour))
	if len(srs) != 1 || srs[0].QuestionID != "cap01" || !srs[0].DueNow {
		t.Fatalf("sprint failedIds should still populate SRS: %+v", srs)
	}
}
