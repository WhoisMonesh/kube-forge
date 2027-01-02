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
	if cmd == "kubectl" && len(args) > 3 && args[0] == "auth" && args[1] == "can-i" {
		if args[2] == "list" && args[3] == "pods" {
			return "yes\n", "", 0, nil
		}
		if args[2] == "get" && args[3] == "pods" && len(args) > 4 && args[4] == "--subresource=log" {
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
	_ = os.WriteFile(tmp, []byte("apiVersion: audit.k8s.io/v1\nkind: Policy\nomitStages:\n  - \"RequestReceived\"\nrules:\n  - level: Metadata\n    resources:\n      - group: \"\"\n        resources: [\"secrets\"]\n  - level: None\n    nonResourceURLs:\n      - /healthz*\n"), 0o600)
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

type richFakeRunner struct{}

func (richFakeRunner) Run(_ context.Context, _ string, args ...string) (string, string, int, error) {
	if len(args) >= 2 && args[0] == "get" {
		switch args[1] {
		case "networkpolicy/deny-all":
			return `{"spec":{"policyTypes":["Ingress","Egress"]}}`, "", 0, nil
		case "pod/hardened":
			return `{"spec":{"securityContext":{"runAsNonRoot":true},"containers":[{"securityContext":{"readOnlyRootFilesystem":true,"allowPrivilegeEscalation":false}}]}}`, "", 0, nil
		case "endpoints":
			return `{"subsets":[{"addresses":[{"ip":"10.42.0.9"},{"ip":"10.42.0.10"}]}]}`, "", 0, nil
		}
	}
	return "", "not found", 1, nil
}

func TestNewSecurityAndNetworkChecks(t *testing.T) {
	r := richFakeRunner{}
	c1 := grader.RunCheck(context.Background(), nil, "q01", bank.CheckSpec{
		ID: "np", Desc: "netpol", Kind: "k8s_netpol_exists", Namespace: "ns", Resource: "deny-all", Contains: "Ingress", Points: 5,
	}, r)
	if !c1.Passed || c1.Earned != 5 {
		t.Fatalf("netpol check failed: %+v", c1)
	}
	c2 := grader.RunCheck(context.Background(), nil, "q01", bank.CheckSpec{
		ID: "ro", Desc: "ro rootfs", Kind: "k8s_container_security", Namespace: "ns", Resource: "pod/hardened", Contains: "readOnlyRootFilesystem", Points: 5,
	}, r)
	if !c2.Passed || c2.Earned != 5 {
		t.Fatalf("container security check failed: %+v", c2)
	}
	c3 := grader.RunCheck(context.Background(), nil, "q01", bank.CheckSpec{
		ID: "ep", Desc: "endpoints", Kind: "k8s_service_endpoints", Namespace: "ns", Resource: "api-svc", Equals: "2", Points: 5,
	}, r)
	if !c3.Passed || c3.Earned != 5 {
		t.Fatalf("service endpoints check failed: %+v", c3)
	}
}

func TestAbsentAndMinLinesChecks(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "policy.yaml")
	_ = os.WriteFile(tmp, []byte("apiVersion: audit.k8s.io/v1\nkind: Policy\nrules:\n  - level: Metadata\n    resources:\n      - group: \"\"\n        resources: [\"secrets\"]\n"), 0o600)

	cPass := grader.RunCheck(context.Background(), nil, "q01", bank.CheckSpec{
		ID: "abs", Desc: "no RequestResponse", Kind: "file_contains", Path: tmp, Contains: "RequestResponse", Absent: true, MinLines: 5, Points: 3,
	}, nil)
	if !cPass.Passed || cPass.Earned != 3 {
		t.Fatalf("expected absent+minLines pass, got %+v", cPass)
	}
	cStub := grader.RunCheck(context.Background(), nil, "q01", bank.CheckSpec{
		ID: "stub", Desc: "must have full manifest", Kind: "file_contains", Path: tmp, Contains: "Policy", MinLines: 20, Points: 3,
	}, nil)
	if cStub.Passed {
		t.Fatalf("expected stub minLines check to fail, got %+v", cStub)
	}
	cAbsentK8s := grader.RunCheck(context.Background(), nil, "q01", bank.CheckSpec{
		ID: "kabs", Desc: "deleted binding absent", Kind: "k8s_exists", Resource: "clusterrolebinding/gone", Absent: true, Points: 4,
	}, richFakeRunner{})
	if !cAbsentK8s.Passed || cAbsentK8s.Earned != 4 {
		t.Fatalf("expected absent k8s_exists pass, got %+v", cAbsentK8s)
	}
}
