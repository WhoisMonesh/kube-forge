package diff

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// Manager tracks baseline snapshots of staged lab files so the UI can show
// View | Edit | Diff vs Initial and the live "Δ N changed" counter.
type Manager struct {
	mu       sync.RWMutex
	rootDir  string
	baseline map[string]string // canonical absolute path -> initial file content
}

func New(rootDir string) *Manager {
	if rootDir == "" {
		rootDir = "/opt/course"
	}
	if abs, err := filepath.Abs(rootDir); err == nil {
		rootDir = abs
	}
	return &Manager{
		rootDir:  filepath.Clean(rootDir),
		baseline: map[string]string{},
	}
}

func (m *Manager) RootDir() string {
	return m.rootDir
}

func (m *Manager) SetRootDir(dir string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rootDir = filepath.Clean(dir)
}

// ResolveSafe validates that p stays strictly inside rootDir (preventing path traversal).
func (m *Manager) ResolveSafe(p string) (string, error) {
	clean := strings.TrimSpace(p)
	if clean == "" {
		return "", fmt.Errorf("empty path")
	}
	// Accept paths relative to rootDir, absolute paths within rootDir, or /opt/course/* mapped
	// transparently into rootDir when running locally without root access to /opt/course.
	if strings.HasPrefix(clean, "/opt/course/") && filepath.Clean(m.rootDir) != "/opt/course" {
		clean = filepath.Join(m.rootDir, strings.TrimPrefix(clean, "/opt/course/"))
	} else if !filepath.IsAbs(clean) {
		clean = strings.TrimPrefix(clean, "rootfs/")
		clean = filepath.Join(m.rootDir, clean)
	}
	clean = filepath.Clean(clean)
	root := filepath.Clean(m.rootDir)
	if clean != root && !strings.HasPrefix(clean, root+string(os.PathSeparator)) {
		return "", fmt.Errorf("path %q is outside lab root %s", p, root)
	}
	return clean, nil
}

// SnapshotBaseline captures the current contents of all files under rootDir as the initial baseline.
func (m *Manager) SnapshotBaseline() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.snapshotLocked()
}

// RefreshBaselineAfterReset clears old snapshots and re-captures rootDir after a reset/re-seed.
func (m *Manager) RefreshBaselineAfterReset() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.snapshotLocked()
}

func (m *Manager) snapshotLocked() error {
	snap := map[string]string{}
	info, err := os.Stat(m.rootDir)
	if err != nil {
		if os.IsNotExist(err) {
			m.baseline = snap
			return nil
		}
		return err
	}
	if !info.IsDir() {
		m.baseline = snap
		return nil
	}
	err = filepath.WalkDir(m.rootDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		fi, statErr := d.Info()
		if statErr != nil || fi.Size() > 512*1024 {
			return nil
		}
		raw, rErr := os.ReadFile(path)
		if rErr != nil {
			return nil
		}
		snap[filepath.Clean(path)] = string(raw)
		return nil
	})
	if err != nil {
		return err
	}
	m.baseline = snap
	return nil
}

// ListFiles lists all regular files currently inside rootDir.
func (m *Manager) ListFiles() ([]string, error) {
	m.mu.RLock()
	root := m.rootDir
	m.mu.RUnlock()
	var out []string
	if _, err := os.Stat(root); err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, err
	}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() || d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		out = append(out, filepath.Clean(path))
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(out)
	return out, nil
}

func (m *Manager) ReadFile(p string) (string, error) {
	abs, err := m.ResolveSafe(p)
	if err != nil {
		return "", err
	}
	raw, err := os.ReadFile(abs)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func (m *Manager) WriteFile(p, content string) error {
	abs, err := m.ResolveSafe(p)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return err
	}
	return os.WriteFile(abs, []byte(content), 0o644)
}

type ChangedFile struct {
	Path    string `json:"path"`
	Status  string `json:"status"` // modified | added | deleted
	Added   int    `json:"added"`
	Removed int    `json:"removed"`
}

type FileDiff struct {
	Path      string `json:"path"`
	Status    string `json:"status"` // unchanged | modified | added | deleted
	Initial   string `json:"initial"`
	Current   string `json:"current"`
	Unified   string `json:"unified"`
	Added     int    `json:"added"`
	Removed   int    `json:"removed"`
	HasChange bool   `json:"hasChange"`
}

// ChangedFiles returns all files that differ from the captured initial baseline.
func (m *Manager) ChangedFiles() []ChangedFile {
	m.mu.RLock()
	base := make(map[string]string, len(m.baseline))
	for k, v := range m.baseline {
		base[k] = v
	}
	root := m.rootDir
	m.mu.RUnlock()

	cur := map[string]string{}
	if _, err := os.Stat(root); err == nil {
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil || d.IsDir() || d.Type()&os.ModeSymlink != 0 {
				return nil
			}
			fi, err := d.Info()
			if err != nil || fi.Size() > 512*1024 {
				return nil
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				return nil
			}
			cur[filepath.Clean(path)] = string(raw)
			return nil
		})
	}

	seen := map[string]bool{}
	var out []ChangedFile
	for p, initContent := range base {
		seen[p] = true
		curContent, ok := cur[p]
		if !ok {
			_, rem := diffCounts(initContent, "")
			out = append(out, ChangedFile{Path: p, Status: "deleted", Added: 0, Removed: rem})
		} else if curContent != initContent {
			add, rem := diffCounts(initContent, curContent)
			out = append(out, ChangedFile{Path: p, Status: "modified", Added: add, Removed: rem})
		}
	}
	for p, curContent := range cur {
		if seen[p] {
			continue
		}
		add, _ := diffCounts("", curContent)
		out = append(out, ChangedFile{Path: p, Status: "added", Added: add, Removed: 0})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	if out == nil {
		return []ChangedFile{}
	}
	return out
}

// UnifiedDiff computes a clean unified diff for a single file against its initial baseline.
func (m *Manager) UnifiedDiff(p string) (FileDiff, error) {
	abs, err := m.ResolveSafe(p)
	if err != nil {
		return FileDiff{}, err
	}
	m.mu.RLock()
	initContent, hasBase := m.baseline[abs]
	m.mu.RUnlock()

	curBytes, readErr := os.ReadFile(abs)
	hasCur := readErr == nil
	curContent := ""
	if hasCur {
		curContent = string(curBytes)
	}
	if !hasBase && !hasCur {
		return FileDiff{}, os.ErrNotExist
	}
	status := "unchanged"
	switch {
	case !hasBase && hasCur:
		status = "added"
	case hasBase && !hasCur:
		status = "deleted"
	case initContent != curContent:
		status = "modified"
	}
	unified, add, rem := buildUnifiedDiff(abs, initContent, curContent)
	return FileDiff{
		Path:      abs,
		Status:    status,
		Initial:   initContent,
		Current:   curContent,
		Unified:   unified,
		Added:     add,
		Removed:   rem,
		HasChange: status != "unchanged",
	}, nil
}

func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	norm := strings.ReplaceAll(s, "\r\n", "\n")
	norm = strings.TrimSuffix(norm, "\n")
	return strings.Split(norm, "\n")
}

// LCS-based unified diff (pure Go stdlib).
func buildUnifiedDiff(path, initial, current string) (string, int, int) {
	if initial == current {
		return "", 0, 0
	}
	a := splitLines(initial)
	b := splitLines(current)
	n, m := len(a), len(b)
	// Fallback to simple whole-file diff for very large files to keep O(n*m) fast.
	if n*m > 250000 {
		var sb strings.Builder
		fmt.Fprintf(&sb, "--- a%s\n+++ b%s\n@@ -1,%d +1,%d @@\n", path, path, n, m)
		for _, ln := range a {
			sb.WriteString("-" + ln + "\n")
		}
		for _, ln := range b {
			sb.WriteString("+" + ln + "\n")
		}
		return sb.String(), m, n
	}
	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i] == b[j] {
				dp[i][j] = dp[i+1][j+1] + 1
			} else if dp[i+1][j] >= dp[i][j+1] {
				dp[i][j] = dp[i+1][j]
			} else {
				dp[i][j] = dp[i][j+1]
			}
		}
	}
	var ops []string
	add, rem := 0, 0
	i, j := 0, 0
	for i < n && j < m {
		if a[i] == b[j] {
			ops = append(ops, " "+a[i])
			i++
			j++
		} else if dp[i+1][j] >= dp[i][j+1] {
			ops = append(ops, "-"+a[i])
			rem++
			i++
		} else {
			ops = append(ops, "+"+b[j])
			add++
			j++
		}
	}
	for i < n {
		ops = append(ops, "-"+a[i])
		rem++
		i++
	}
	for j < m {
		ops = append(ops, "+"+b[j])
		add++
		j++
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "--- a%s\n+++ b%s\n@@ -1,%d +1,%d @@\n", path, path, n, m)
	for _, op := range ops {
		sb.WriteString(op + "\n")
	}
	return sb.String(), add, rem
}

func diffCounts(initial, current string) (int, int) {
	_, add, rem := buildUnifiedDiff("", initial, current)
	return add, rem
}
