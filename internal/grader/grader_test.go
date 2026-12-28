package grader_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"kube-forge/internal/bank"
	"kube-forge/internal/grader"
)

type fakeRunner struct{}

func (fakeRunner) Run(_ context.Context, cmd string, args ...string) (string, string, int, error) {
	time.Sleep(15 * time.Millisecond) // prove parallel execution runs faster than serial
	if cmd == "kubectl" && len(args) > 1 && args[0] == "get" {
		if args[1] == "namespace/ci-alpha" || args[1] == "serviceaccount/deployer-bot" {
			return "ok", "", 0, nil
		}
	}
	if cmd == "kubectl" && len(args) > 2 && args[0] == "auth" && args[1] == "can-i" {
		if args[2] == "list" {
			return "yes\n", "", 0, nil
		}
		return "no\n", "", 1, nil
	}
	return "", "not found", 1, nil
}

func TestParallelDeclarativeGrader(t *testing.T) {
	b, err := bank.LoadBank("../../banks/cka-lite")
	if err != nil {
		t.Fatal(err)
	}
	params := map[string]map[string]string{
		"q01": {"namespace": "ci-alpha", "sa": "deployer-bot", "role": "pod-reader-1234"},
		"q02": {"namespace": "edge-web", "service": "orders-svc", "routeName": "route-abcd", "port": "8080"},
		"q03": {"namespace": "work-one", "app": "metrics-worker", "replicas": "3"},
	}
	res := grader.Grade(context.Background(), b, []string{"q01", "q02", "q03"}, grader.Options{
		Workers: 3,
		Runner:  fakeRunner{},
		Params:  params,
	})
	if res.Questions[0].Verdict != "correct" || res.Questions[0].Earned != 8 {
		t.Fatalf("expected q01 correct 8/8, got %+v", res.Questions[0])
	}
	// 3 drawn domains have weights 25, 20, 20 (sum 65): 25/65 = 38.46% -> 38%
	if res.Percent != 38 {
		t.Fatalf("expected domain-weighted score 38%%, got %d%%", res.Percent)
	}
}

func TestMCQGrading(t *testing.T) {
	b, err := bank.LoadBank("../../banks/kcsa-original")
	if err != nil {
		t.Fatal(err)
	}
	res := grader.Grade(context.Background(), b, []string{"q01", "q02", "q03", "q04"}, grader.Options{
		Answers: map[string][]int{
			"q01": {1},
			"q02": {0, 1, 2},
			"q03": {1},
			"q04": {0},
		},
	})
	if res.Percent != 100 || !res.Passed {
		t.Fatalf("expected 100%% pass, got %d%% passed=%v", res.Percent, res.Passed)
	}
}

func TestFileContainsAuditPolicy(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "audit.yaml")
	_ = os.WriteFile(tmp, []byte("apiVersion: audit.k8s.io/v1\nkind: Policy\nrules:\n- level: Metadata\n  resources:\n  - resources: [secrets]\n"), 0o600)
	b, err := bank.LoadBank("../../banks/cks-lab")
	if err != nil {
		t.Fatal(err)
	}
	res := grader.Grade(context.Background(), b, []string{"q02"}, grader.Options{
		Params: map[string]map[string]string{"q02": {"auditPath": tmp}},
	})
	if res.Questions[0].Verdict != "correct" {
		t.Fatalf("expected audit policy check to pass, got %+v", res.Questions[0])
	}
}
