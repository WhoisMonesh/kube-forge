package grader

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"testing"

	"kube-forge/internal/bank"
)

func TestBehavioralChecks(t *testing.T) {
	dir := t.TempDir()

	yamlFile := filepath.Join(dir, "deploy.yaml")
	yamlContent := `apiVersion: apps/v1
kind: Deployment
metadata:
  name: web-api
  namespace: prod
spec:
  replicas: 3
  template:
    spec:
      containers:
        - name: api
          image: nginx:1.27-alpine
          ports:
            - containerPort: 8080
          securityContext:
            runAsNonRoot: true
            privileged: false
`
	if err := os.WriteFile(yamlFile, []byte(yamlContent), 0o600); err != nil {
		t.Fatal(err)
	}

	jsonFile := filepath.Join(dir, "audit.json")
	if err := os.WriteFile(jsonFile, []byte(`{"policy":{"level":"Metadata","rules":[{"verb":"create","port":6443}]}}`), 0o600); err != nil {
		t.Fatal(err)
	}

	iniFile := filepath.Join(dir, "kubelet.service")
	iniContent := `[Unit]
Description=Kubernetes Kubelet

[Service]
ExecStart=/usr/local/bin/kubelet --config=/var/lib/kubelet/config.yaml
Restart=always
`
	if err := os.WriteFile(iniFile, []byte(iniContent), 0o600); err != nil {
		t.Fatal(err)
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	port := ln.Addr().(*net.TCPAddr).Port

	cases := []bank.CheckSpec{
		{ID: "y1", Kind: "yaml_key", Path: yamlFile, Key: "spec.replicas", Equals: "3", Points: 2, MinLines: 5},
		{ID: "y2", Kind: "yaml_key", Path: yamlFile, Key: "spec.template.spec.containers.0.image", Equals: "nginx:1.27-alpine", Points: 2},
		{ID: "y3", Kind: "yaml_key", Path: yamlFile, Key: "spec.template.spec.containers.0.securityContext.privileged", Equals: "false", Points: 2},
		{ID: "y4", Kind: "yaml_key", Path: yamlFile, Key: "spec.template.spec.containers.0.securityContext.privileged", Equals: "true", Absent: true, Points: 1},
		{ID: "j1", Kind: "json_key", Path: jsonFile, Key: "policy.rules.0.port", Equals: "6443", Points: 2},
		{ID: "j2", Kind: "json_key", Path: jsonFile, Key: "policy.level", Contains: "Meta", Points: 1},
		{ID: "i1", Kind: "ini_value", Path: iniFile, Section: "Service", Key: "Restart", Equals: "always", Points: 2},
		{ID: "i2", Kind: "systemd_directive", Path: iniFile, Section: "Service", Key: "ExecStart", Contains: "--config=", Points: 2},
		{ID: "r1", Kind: "regex_match", Path: yamlFile, Regex: `nginx:1\.27-alpine`, Points: 1, MinLines: 5},
		{ID: "r2", Kind: "regex_match", Path: yamlFile, Regex: `privileged:\s*true`, Absent: true, Points: 1},
		{ID: "c1", Kind: "command_exit", Command: "echo ok-ready", Expect: "0", Contains: "ok-ready", Points: 1},
		{ID: "t1", Kind: "tcp_listen", Port: port, Points: 1},
	}

	b := &bank.Bank{ID: "test", Dir: dir}
	for _, c := range cases {
		res := RunCheck(context.Background(), b, "q01", c, LocalRunner{})
		if !res.Passed || res.Earned != c.Points {
			t.Errorf("check %s (%s) failed: passed=%v earned=%d msg=%s actual=%q expect=%q",
				c.ID, c.Kind, res.Passed, res.Earned, res.Message, res.Actual, res.Expect)
		}
	}

	// Anti-stub minLines check must fail when file is shorter than minLines.
	stub := filepath.Join(dir, "stub.yaml")
	_ = os.WriteFile(stub, []byte("replicas: 3\n"), 0o600)
	res := RunCheck(context.Background(), b, "q01", bank.CheckSpec{
		ID: "stub", Kind: "yaml_key", Path: stub, Key: "replicas", Equals: "3", MinLines: 4, Points: 2,
	}, LocalRunner{})
	if res.Passed {
		t.Errorf("expected minLines anti-stub check to fail on 1-line stub")
	}
}
