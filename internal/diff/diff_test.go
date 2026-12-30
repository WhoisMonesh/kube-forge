package diff

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDiffBaselineAndUnified(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "cap01", "deployment.yaml")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	initial := "apiVersion: apps/v1\nkind: Deployment\nspec:\n  replicas: 1\n"
	if err := os.WriteFile(p, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}

	m := New(root)
	if err := m.SnapshotBaseline(); err != nil {
		t.Fatal(err)
	}
	if ch := m.ChangedFiles(); len(ch) != 0 {
		t.Fatalf("expected 0 changed files initially, got %d", len(ch))
	}

	updated := "apiVersion: apps/v1\nkind: Deployment\nspec:\n  replicas: 3\n"
	if err := m.WriteFile(p, updated); err != nil {
		t.Fatal(err)
	}
	ch := m.ChangedFiles()
	if len(ch) != 1 || ch[0].Status != "modified" || ch[0].Added != 1 || ch[0].Removed != 1 {
		t.Fatalf("unexpected changed files: %+v", ch)
	}
	d, err := m.UnifiedDiff(p)
	if err != nil {
		t.Fatal(err)
	}
	if !d.HasChange || !strings.Contains(d.Unified, "-  replicas: 1") || !strings.Contains(d.Unified, "+  replicas: 3") {
		t.Fatalf("unexpected unified diff:\n%s", d.Unified)
	}

	// /opt/course/* must transparently map inside rootDir when rootDir != /opt/course.
	mapped, err := m.ResolveSafe("/opt/course/cap01/deployment.yaml")
	if err != nil || mapped != p {
		t.Fatalf("expected /opt/course mapping to %q, got %q (err=%v)", p, mapped, err)
	}

	// Path traversal must be rejected.
	if _, err := m.ResolveSafe("../../etc/passwd"); err == nil {
		t.Fatalf("expected traversal rejection")
	}
	if _, err := m.ResolveSafe("/opt/course/../../etc/passwd"); err == nil {
		t.Fatalf("expected /opt/course traversal rejection")
	}

	// Refresh baseline clears diffs.
	if err := m.RefreshBaselineAfterReset(); err != nil {
		t.Fatal(err)
	}
	if ch := m.ChangedFiles(); len(ch) != 0 {
		t.Fatalf("expected 0 changed after baseline refresh, got %d", len(ch))
	}
}
