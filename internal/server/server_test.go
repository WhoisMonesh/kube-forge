package server_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"kube-forge/internal/server"
)

func TestServerGatesAndMCQFlow(t *testing.T) {
	s, err := server.New(server.Config{
		BanksDir: "../../banks",
		StateDir: t.TempDir(),
	})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()

	// Cross-site mutating request must be blocked.
	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/session/start", bytes.NewBufferString(`{}`))
	req.Header.Set("Origin", "https://evil.example")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 on cross-site POST, got %d", resp.StatusCode)
	}

	// Start exam-mode KCNA session.
	resp, err = http.Post(ts.URL+"/api/session/start", "application/json", bytes.NewBufferString(`{"bankId":"kcna-original","mode":"exam"}`))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("start failed: %d", resp.StatusCode)
	}

	// Solution must be gated (403) during exam mode.
	resp, err = http.Get(ts.URL + "/api/questions/q01/solution")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for solution in exam mode, got %d", resp.StatusCode)
	}

	// End & grade.
	resp, err = http.Post(ts.URL+"/api/session/end", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	var out struct {
		BankID string `json:"bankId"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || out.BankID != "kcna-original" {
		t.Fatalf("unexpected end response: %d %+v", resp.StatusCode, out)
	}

	// Solution unlocked after exam ends.
	resp, err = http.Get(ts.URL + "/api/questions/q01/solution")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 for solution after end, got %d", resp.StatusCode)
	}
}

func TestReadyAndSecurityGates(t *testing.T) {
	s, err := server.New(server.Config{
		BanksDir: "../../banks",
		StateDir: t.TempDir(),
	})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()

	// Readiness probe JSON.
	resp, err := http.Get(ts.URL + "/api/ready")
	if err != nil {
		t.Fatal(err)
	}
	var ready struct {
		Ready          bool `json:"ready"`
		BankCount      int  `json:"bankCount"`
		TotalQuestions int  `json:"totalQuestions"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&ready)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !ready.Ready || ready.BankCount != 6 || ready.TotalQuestions != 248 {
		t.Fatalf("unexpected /api/ready: %d %+v", resp.StatusCode, ready)
	}

	// System namespace logs must be forbidden.
	resp, err = http.Get(ts.URL + "/api/lab/pod-logs?ns=kube-system&pod=coredns-123")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for kube-system pod logs, got %d", resp.StatusCode)
	}

	// Invalid pod name must be rejected.
	resp, err = http.Get(ts.URL + "/api/lab/pod-logs?ns=default&pod=bad;rm")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid pod name, got %d", resp.StatusCode)
	}

	// check-all must be forbidden outside training mode.
	resp, err = http.Post(ts.URL+"/api/questions/check-all", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for check-all while idle, got %d", resp.StatusCode)
	}
}

func TestRetryFailedTasksUsesFreshSeedAndNames(t *testing.T) {
	s, err := server.New(server.Config{
		BanksDir: "../../banks",
		StateDir: t.TempDir(),
	})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()

	// Start an initial CKA session with a known seed.
	resp, err := http.Post(ts.URL+"/api/session/start", "application/json", bytes.NewBufferString(`{"bankId":"cka-lite","mode":"training","seed":"a1b2c3"}`))
	if err != nil {
		t.Fatal(err)
	}
	var first struct {
		Seed        string                       `json:"seed"`
		QuestionIDs []string                     `json:"questionIds"`
		Params      map[string]map[string]string `json:"params"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&first)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || len(first.QuestionIDs) < 2 {
		t.Fatalf("initial start failed: %d %+v", resp.StatusCode, first)
	}

	// Reset session so we can retry a subset of failed tasks.
	reqDel, _ := http.NewRequest(http.MethodDelete, ts.URL+"/api/session", nil)
	rDel, err := http.DefaultClient.Do(reqDel)
	if err != nil {
		t.Fatal(err)
	}
	rDel.Body.Close()

	retryIDs := []string{first.QuestionIDs[0], first.QuestionIDs[1]}
	payload, _ := json.Marshal(map[string]any{
		"bankId":      "cka-lite",
		"mode":        "training",
		"questionIds": retryIDs,
		"retryOfSeed": first.Seed,
	})
	resp, err = http.Post(ts.URL+"/api/session/start", "application/json", bytes.NewReader(payload))
	if err != nil {
		t.Fatal(err)
	}
	var retried struct {
		Seed        string                       `json:"seed"`
		RetryOfSeed string                       `json:"retryOfSeed"`
		QuestionIDs []string                     `json:"questionIds"`
		Params      map[string]map[string]string `json:"params"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&retried)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("retry start failed: %d", resp.StatusCode)
	}
	if retried.Seed == first.Seed {
		t.Fatalf("expected fresh seed != %s, got %s", first.Seed, retried.Seed)
	}
	if retried.RetryOfSeed != first.Seed {
		t.Fatalf("expected retryOfSeed=%s, got %s", first.Seed, retried.RetryOfSeed)
	}
	if len(retried.QuestionIDs) != 2 || retried.QuestionIDs[0] != retryIDs[0] || retried.QuestionIDs[1] != retryIDs[1] {
		t.Fatalf("expected exact retried IDs %v, got %v", retryIDs, retried.QuestionIDs)
	}
	// Verify at least one rendered param changed across the retried tasks.
	changed := false
	for _, id := range retryIDs {
		for k, v := range first.Params[id] {
			if retried.Params[id][k] != v {
				changed = true
				break
			}
		}
	}
	if !changed {
		t.Fatalf("expected retry params to differ from original seed params")
	}
}
