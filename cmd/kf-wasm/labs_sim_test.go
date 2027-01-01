//go:build js && wasm

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"kube-forge/internal/bank"
	"kube-forge/internal/grader"
)

// TestAllHandsOnLabsWasmSimThreePhase runs every hands-on lab through the browser
// in-memory cluster: setup seeds (pre-check must fail), the solution's bash blocks
// run through the simulated shell (must exit 0 cleanly), and checks must then pass.
func TestAllHandsOnLabsWasmSimThreePhase(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "web", "public", "wasm", "banks.json"))
	if err != nil {
		t.Skipf("banks.json missing: %v", err)
	}
	// Build an engine off the exported bundle (same JSON the browser loads).
	forceSeed := os.Getenv("KF_LAB_SEED")
	if forceSeed == "" {
		forceSeed = "a1b2c3"
	}
	var bundle wasmBundle
	if err := json.Unmarshal(raw, &bundle); err != nil {
		t.Fatal(err)
	}
	_ = bundle

	// Load the real banks so we can resolve parameters deterministically.
	root := filepath.Join("..", "..", "banks")
	bashRe := regexp.MustCompile("(?s)```(?:bash|sh|shell)\\n(.*?)```")
	for _, bid := range []string{"cka-lite", "ckad-lite", "cks-lab", "capstone-incidents"} {
		b, err := bank.LoadBank(filepath.Join(root, bid))
		if err != nil {
			t.Fatalf("load %s: %v", bid, err)
		}
		for _, q := range b.Questions {
			q := q
			t.Run(bid+"/"+q.ID, func(t *testing.T) {
				params := bank.ResolveParams(forceSeed, q)
				rawSetup, err := os.ReadFile(b.RuntimePath(q.ID, "setup.sh"))
				if err != nil {
					t.Skipf("no setup.sh: %v", err)
				}
				setup, err := bank.RenderText(string(rawSetup), params)
				if err != nil {
					t.Fatalf("render setup: %v", err)
				}
				renderedSol, err := b.ReadSolution(q.ID, params)
				if err != nil {
					t.Fatalf("read solution: %v", err)
				}
				ms := bashRe.FindAllStringSubmatch(renderedSol, -1)
				var blocks []string
				for _, m := range ms {
					blocks = append(blocks, m[1])
				}
				checks, err := b.ReadChecks(q.ID, params)
				if err != nil {
					t.Fatalf("read checks: %v", err)
				}
				scripts := map[string]string{}
				for _, c := range checks {
					if c.Kind == "script" && c.Script != "" {
						sc, err := os.ReadFile(b.PrivatePath(q.ID, c.Script))
						if err != nil {
							t.Fatalf("read script %s: %v", c.Script, err)
						}
						sr, err := bank.RenderText(string(sc), params)
						if err != nil {
							t.Fatalf("render script %s: %v", c.Script, err)
						}
						scripts[c.Script] = sr
					}
				}
				bb := &wasmBankBundle{Exam: *b}
				bb.Assets = map[string]wasmAsset{q.ID: {Setup: setup, Checks: checks, Scripts: scripts}}
				e := &engine{cluster: newMemCluster(), params: map[string]map[string]string{q.ID: params}, banks: map[string]*wasmBankBundle{bid: bb}, bankID: bid, qIDs: []string{q.ID}}
				if res := e.cluster.runScript(setup); res.code != 0 {
					t.Fatalf("setup failed (exit %d): %s %s", res.code, res.stdout, res.stderr)
				}
				pre := e.gradeQuestion(bb, q.ID)
				if pre.Total == 0 || pre.Earned >= pre.Total {
					t.Fatalf("PHASE 1 FAILED (free pass %d/%d): %+v", pre.Earned, pre.Total, pre.Checks)
				}
				for i, blk := range blocks {
					res := e.cluster.runScript(blk)
					if res.code != 0 || strings.Contains(res.stderr, "command not found") {
						t.Fatalf("PHASE 2 FAILED block %d exit=%d\nstderr=%s\nstdout=%s\nscript:\n%s", i, res.code, res.stderr, res.stdout, blk)
					}
				}
				post := e.gradeQuestion(bb, q.ID)
				if post.Earned != post.Total {
					var fails []grader.CheckResult
					for _, c := range post.Checks {
						if !c.Passed {
							fails = append(fails, c)
						}
					}
					t.Fatalf("PHASE 3 FAILED (%d/%d) failed=%s", post.Earned, post.Total, dumpChecks(fails))
				}
			})
		}
	}
}

func dumpChecks(cs []grader.CheckResult) string {
	b, _ := json.Marshal(cs)
	return string(b)
}
