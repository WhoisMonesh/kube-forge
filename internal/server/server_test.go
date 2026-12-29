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
	if resp.StatusCode != http.StatusOK || !ready.Ready || ready.BankCount != 5 || ready.TotalQuestions != 223 {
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
