package updater_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"kube-forge/internal/updater"
)

func TestCheckDetectsNewCommitAndChangelog(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/repos/WhoisMonesh/kube-forge/commits":
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{
					"sha":      "abcdef1234567890",
					"html_url": "https://github.com/WhoisMonesh/kube-forge/commit/abcdef1",
					"commit": map[string]any{
						"message": "fix(grader): improve live probe grading\n\ndetails",
						"author":  map[string]any{"name": "Monesh", "date": "2026-12-29T08:00:00Z"},
					},
				},
				{
					"sha":      "1111111222222222",
					"html_url": "https://github.com/WhoisMonesh/kube-forge/commit/1111111",
					"commit": map[string]any{
						"message": "feat(ota): add direct browser update",
						"author":  map[string]any{"name": "Monesh", "date": "2026-12-29T07:50:00Z"},
					},
				},
				{
					"sha":      "0000000aaaaaaaaa",
					"html_url": "https://github.com/WhoisMonesh/kube-forge/commit/0000000",
					"commit": map[string]any{
						"message": "chore: installed baseline",
						"author":  map[string]any{"name": "Monesh", "date": "2026-12-29T07:00:00Z"},
					},
				},
			})
		case "/repos/WhoisMonesh/kube-forge/releases/latest":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"tag_name": "v0.6.0",
				"html_url": "https://github.com/WhoisMonesh/kube-forge/releases/tag/v0.6.0",
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	m := updater.New(updater.Options{
		Repo:       "WhoisMonesh/kube-forge",
		Channel:    "stable",
		Branch:     "main",
		Version:    "0.5.0",
		Commit:     "0000000",
		Profile:    "lite+desktop",
		RepoDir:    t.TempDir(),
		APIBaseURL: srv.URL,
		CacheTTL:   5 * time.Minute,
	})

	st := m.Check(context.Background(), true)
	if !st.UpdateAvailable {
		t.Fatalf("expected UpdateAvailable=true, got %+v", st)
	}
	if st.LatestVersion != "0.6.0" || st.LatestCommit != "abcdef1" {
		t.Fatalf("unexpected latest metadata: %+v", st)
	}
	if len(st.Changelog) != 2 {
		t.Fatalf("expected 2 new changelog entries before baseline 0000000, got %d: %+v", len(st.Changelog), st.Changelog)
	}
	if st.Changelog[0].Kind != "fix" || st.Changelog[1].Kind != "feat" {
		t.Fatalf("unexpected commit kinds: %+v", st.Changelog)
	}
	if st.Mode != "docker" || st.CanDirectApply {
		t.Fatalf("expected docker cli-update mode, got mode=%s canDirect=%v", st.Mode, st.CanDirectApply)
	}
}

func TestCheckUpToDateAndDismiss(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/repos/WhoisMonesh/kube-forge/commits" {
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{
					"sha": "1234567abcdef",
					"commit": map[string]any{
						"message": "chore: current commit",
						"author":  map[string]any{"name": "Monesh", "date": "2026-12-29T08:00:00Z"},
					},
				},
			})
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	m := updater.New(updater.Options{
		Version:    "0.5.0",
		Commit:     "1234567",
		Profile:    "apple+desktop",
		RepoDir:    t.TempDir(),
		APIBaseURL: srv.URL,
	})
	st := m.Check(context.Background(), true)
	if st.UpdateAvailable {
		t.Fatalf("expected UpdateAvailable=false when SHA matches, got %+v", st)
	}
	if st.Mode != "apple" || st.ManualCommand != "kube-forge update --profile apple" {
		t.Fatalf("unexpected apple mode config: %+v", st)
	}
	d := m.Dismiss("9999999")
	if d.DismissedCommit != "9999999" {
		t.Fatalf("expected dismissed commit 9999999, got %q", d.DismissedCommit)
	}
}

func TestReloadBanksCallback(t *testing.T) {
	m := updater.New(updater.Options{
		Version: "0.7.1",
		Commit:  "1234567",
		RepoDir: t.TempDir(),
		OnReloadBanks: func() (int, int, error) {
			return 6, 243, nil
		},
	})
	b, q, err := m.ReloadBanks()
	if err != nil || b != 6 || q != 243 {
		t.Fatalf("unexpected reload result: b=%d q=%d err=%v", b, q, err)
	}
}

func TestCheckDetectsNewerReleaseVersion(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/repos/WhoisMonesh/kube-forge/commits":
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{
					"sha": "1234567abcdef",
					"commit": map[string]any{
						"message": "chore: release cut",
						"author":  map[string]any{"name": "Monesh", "date": "2026-12-30T03:00:00Z"},
					},
				},
			})
		case "/repos/WhoisMonesh/kube-forge/releases/latest":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"tag_name": "v0.8.0",
				"html_url": "https://github.com/WhoisMonesh/kube-forge/releases/tag/v0.8.0",
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	m := updater.New(updater.Options{
		Version:    "0.7.1",
		Commit:     "1234567",
		RepoDir:    t.TempDir(),
		APIBaseURL: srv.URL,
	})
	st := m.Check(context.Background(), true)
	if !st.UpdateAvailable || st.UpdateReason != "release" || st.LatestVersion != "0.8.0" {
		t.Fatalf("expected release update v0.8.0, got %+v", st)
	}
}

func TestCheckSuppressesFalsePopupWhenRemoteIsBehind(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/repos/WhoisMonesh/kube-forge/commits":
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{
					"sha": "0c7fbd7000000000",
					"commit": map[string]any{
						"message": "fix: older cached commit",
						"author":  map[string]any{"name": "Monesh", "date": "2026-12-30T10:50:00Z"},
					},
				},
			})
		case "/repos/WhoisMonesh/kube-forge/compare/1b6c100...0c7fbd7":
			_ = json.NewEncoder(w).Encode(map[string]any{"status": "behind"})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	m := updater.New(updater.Options{
		Repo:       "WhoisMonesh/kube-forge",
		Channel:    "stable",
		Branch:     "main",
		Version:    "0.7.1",
		Commit:     "1b6c100",
		Profile:    "lite+desktop",
		RepoDir:    t.TempDir(),
		APIBaseURL: srv.URL,
	})
	st := m.Check(context.Background(), true)
	if st.UpdateAvailable {
		t.Fatalf("expected UpdateAvailable=false when remote is behind current commit, got %+v", st)
	}
	if st.LatestCommit != "1b6c100" {
		t.Fatalf("expected LatestCommit synced to 1b6c100, got %s", st.LatestCommit)
	}
}

func TestCheckStableIgnoresSameVersionCommits(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/repos/WhoisMonesh/kube-forge/commits":
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{
					"sha": "ab22417000000000",
					"commit": map[string]any{
						"message": "ci: trigger nightly Pages after automated dev sync",
						"author":  map[string]any{"name": "Monesh", "date": "2027-01-02T06:00:00Z"},
					},
				},
			})
		case "/repos/WhoisMonesh/kube-forge/releases/latest":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"tag_name": "v0.8.0",
				"html_url": "https://github.com/WhoisMonesh/kube-forge/releases/tag/v0.8.0",
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	// Stable ignores same-version commits (prevents CI/docs popup spam on all OSes).
	stable := updater.New(updater.Options{
		Repo:       "WhoisMonesh/kube-forge",
		Channel:    "stable",
		Branch:     "main",
		Version:    "0.8.0",
		Commit:     "8380f6b",
		Profile:    "lite+desktop",
		RepoDir:    t.TempDir(),
		APIBaseURL: srv.URL,
	})
	st := stable.Check(context.Background(), true)
	if st.UpdateAvailable {
		t.Fatalf("expected stable UpdateAvailable=false on same version v0.8.0, got %+v", st)
	}

	// Nightly still tracks individual commits.
	nightly := updater.New(updater.Options{
		Repo:       "WhoisMonesh/kube-forge",
		Channel:    "nightly",
		Branch:     "dev",
		Version:    "0.8.0",
		Commit:     "8380f6b",
		Profile:    "lite+desktop",
		RepoDir:    t.TempDir(),
		APIBaseURL: srv.URL,
	})
	nt := nightly.Check(context.Background(), true)
	if !nt.UpdateAvailable || nt.UpdateReason != "commit" {
		t.Fatalf("expected nightly UpdateAvailable=true (commit), got %+v", nt)
	}
}
