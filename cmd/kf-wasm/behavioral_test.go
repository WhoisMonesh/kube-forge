package main

import (
	"kube-forge/internal/bank"
	"kube-forge/internal/grader"
	"testing"
)

func TestWasmLookupYAMLNestedAndList(t *testing.T) {
	text := "spec:\n  template:\n    spec:\n      containers:\n        - name: app\n          image: demo:v1\n          readinessProbe:\n            httpGet:\n              port: 8080\n"
	for _, tc := range []struct{ path, want string }{{"spec.template.spec.containers.0.image", "demo:v1"}, {"spec.template.spec.containers.0.readinessProbe.httpGet.port", "8080"}} {
		got, ok := wasmLookupYAML(text, tc.path)
		if !ok || got != tc.want {
			t.Fatalf("%s: got %q, found=%v", tc.path, got, ok)
		}
	}
}

func TestWasmBehavioralChecks(t *testing.T) {
	cases := []struct {
		kind, body string
		c          bank.CheckSpec
	}{
		{"regex_match", "mode=secure\n", bank.CheckSpec{Kind: "regex_match", Regex: `mode=secure`, Points: 2}},
		{"json_key", `{"enabled":true,"limits":{"cpu":"500m"}}`, bank.CheckSpec{Kind: "json_key", Key: "limits.cpu", Equals: "500m", Points: 2}},
		{"systemd_directive", "[Service]\nRestart=always\n", bank.CheckSpec{Kind: "systemd_directive", Section: "Service", Key: "Restart", Equals: "always", Points: 2}},
	}
	for _, tc := range cases {
		cr := grader.CheckResult{Kind: tc.kind}
		if !applyWasmBehavioralCheck(&cr, tc.c, tc.body) || !cr.Passed || cr.Earned != 2 {
			t.Fatalf("%s failed: %+v", tc.kind, cr)
		}
	}
}
