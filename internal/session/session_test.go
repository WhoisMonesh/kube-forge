package session

import (
	"testing"
	"time"
)

func TestSessionExpiryEnforcement(t *testing.T) {
	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	m, err := NewManager("", func() time.Time { return now })
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	_, err = m.Start("cka-lite", ModeExam, "abcdef", "deadbeef", nil, []string{"q01"}, nil, 10*time.Minute)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if err := m.SetAnswer("q01", []int{1}); err != nil {
		t.Fatalf("expected answer allowed before expiry, got %v", err)
	}
	if rem := m.Snapshot().RemainingSeconds(now); rem != 600 {
		t.Fatalf("expected 600s remaining, got %d", rem)
	}

	// Advance past expiry.
	now = now.Add(11 * time.Minute)
	snap := m.Snapshot()
	if !snap.Expired(now) {
		t.Fatalf("expected session to be expired")
	}
	if rem := snap.RemainingSeconds(now); rem != 0 {
		t.Fatalf("expected 0s remaining, got %d", rem)
	}
	if err := m.SetAnswer("q01", []int{2}); err == nil {
		t.Fatalf("expected SetAnswer to fail after expiry")
	}
	if err := m.Focus("q01"); err == nil {
		t.Fatalf("expected Focus to fail after expiry")
	}
	// End must still succeed so the user can grade their attempt.
	if _, err := m.End(); err != nil {
		t.Fatalf("expected End to succeed after expiry, got %v", err)
	}
}
