package updater

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Build-time metadata populated via -ldflags when compiling kf-server.
var (
	DefaultVersion = "0.7.1"
	DefaultCommit  = ""
	DefaultChannel = "stable"
	DefaultBuiltAt = ""
)

type ChangeEntry struct {
	SHA     string `json:"sha"`
	Title   string `json:"title"`
	Author  string `json:"author,omitempty"`
	Date    string `json:"date,omitempty"`
	URL     string `json:"url,omitempty"`
	Kind    string `json:"kind,omitempty"` // fix | feat | perf | docs | chore
}

type Status struct {
	Repo            string        `json:"repo"`
	Channel         string        `json:"channel"`
	Branch          string        `json:"branch"`
	Mode            string        `json:"mode"` // local-go | docker | apple | standalone
	CurrentVersion  string        `json:"currentVersion"`
	CurrentCommit   string        `json:"currentCommit"`
	BuiltAt         string        `json:"builtAt,omitempty"`
	LatestVersion   string        `json:"latestVersion"`
	LatestCommit    string        `json:"latestCommit"`
	LatestTitle     string        `json:"latestTitle,omitempty"`
	ReleaseURL      string        `json:"releaseUrl,omitempty"`
	CompareURL      string        `json:"compareUrl,omitempty"`
	UpdateAvailable bool          `json:"updateAvailable"`
	UpdateReason    string        `json:"updateReason,omitempty"` // release | commit | preview
	CanDirectApply  bool          `json:"canDirectApply"`
	CanSelfUpdate   bool          `json:"canSelfUpdate"`
	ApplyMethod     string        `json:"applyMethod"` // git-hot-reload | cli-update | reload-banks
	ManualCommand   string        `json:"manualCommand"`
	Changelog       []ChangeEntry `json:"changelog,omitempty"`
	LastCheckedAt   string        `json:"lastCheckedAt,omitempty"`
	DismissedCommit string        `json:"dismissedCommit,omitempty"`
	State           string        `json:"state"` // idle | checking | updating | updated | restart-required | error
	Step            string        `json:"step,omitempty"`
	Log             []string      `json:"log,omitempty"`
	Error           string        `json:"error,omitempty"`
	CheckError      string        `json:"checkError,omitempty"`
}

type Options struct {
	Repo          string
	Channel       string // stable | nightly
	Branch        string // main | dev
	Version       string
	Commit        string
	BuiltAt       string
	Profile       string
	RepoDir       string
	APIBaseURL    string // override for tests (defaults to https://api.github.com)
	CacheTTL      time.Duration
	Disabled      bool
	WebhookURL    string // optional host OTA trigger for Docker/Apple modes (KF_UPDATE_WEBHOOK)
	HTTPClient    *http.Client
	OnReloadBanks func() (int, int, error)
	OnRestart     func() // optional hook; defaults to in-place binary re-exec in local-go mode
}

type Manager struct {
	mu           sync.RWMutex
	applyMu      sync.Mutex
	opts         Options
	client       *http.Client
	status       Status
	cachedAt     time.Time
	runningApply bool
}

func New(opts Options) *Manager {
	if opts.Repo == "" {
		opts.Repo = envOr("KF_UPDATE_REPO", "WhoisMonesh/kube-forge")
	}
	if opts.Channel == "" {
		opts.Channel = envOr("KF_UPDATE_CHANNEL", DefaultChannel)
	}
	if opts.Branch == "" {
		if opts.Channel == "nightly" {
			opts.Branch = "dev"
		} else {
			opts.Branch = "main"
		}
	}
	if opts.Version == "" {
		opts.Version = envOr("KF_VERSION", DefaultVersion)
	}
	if opts.Commit == "" {
		opts.Commit = envOr("KF_COMMIT", DefaultCommit)
	}
	if opts.BuiltAt == "" {
		opts.BuiltAt = envOr("KF_BUILT_AT", DefaultBuiltAt)
	}
	if opts.CacheTTL <= 0 {
		opts.CacheTTL = 2 * time.Minute
	}
	if opts.WebhookURL == "" {
		opts.WebhookURL = envOr("KF_UPDATE_WEBHOOK", "")
	}
	if opts.APIBaseURL == "" {
		opts.APIBaseURL = strings.TrimRight(envOr("KF_UPDATE_API_BASE", "https://api.github.com"), "/")
	}
	if opts.RepoDir == "" {
		if wd, err := os.Getwd(); err == nil {
			opts.RepoDir = wd
		}
	}
	// Resolve commit from local git repo if not embedded via ldflags.
	if opts.Commit == "" && hasGitRepo(opts.RepoDir) {
		if sha, err := gitShortSHA(context.Background(), opts.RepoDir); err == nil {
			opts.Commit = sha
		}
	}
	// Resolve VERSION file if present.
	if vFile := filepath.Join(opts.RepoDir, "VERSION"); fileExists(vFile) {
		if raw, err := os.ReadFile(vFile); err == nil {
			if v := strings.TrimSpace(string(raw)); v != "" {
				opts.Version = v
			}
		}
	}

	client := opts.HTTPClient
	if client == nil {
		client = &http.Client{
			Timeout: 8 * time.Second,
			Transport: &http.Transport{
				Proxy: http.ProxyFromEnvironment,
			},
		}
	}

	mode, canApply, applyMethod, manualCmd := detectMode(opts.Profile, opts.RepoDir, opts.Branch)
	if opts.WebhookURL != "" && !canApply {
		canApply = true
		applyMethod = "webhook-auto-upgrade"
	}
	m := &Manager{
		opts:   opts,
		client: client,
		status: Status{
			Repo:           opts.Repo,
			Channel:        opts.Channel,
			Branch:         opts.Branch,
			Mode:           mode,
			CurrentVersion: opts.Version,
			CurrentCommit:  opts.Commit,
			BuiltAt:        opts.BuiltAt,
			LatestVersion:  opts.Version,
			LatestCommit:   opts.Commit,
			CanDirectApply: canApply,
			CanSelfUpdate:  canApply,
			ApplyMethod:    applyMethod,
			ManualCommand:  manualCmd,
			State:          "idle",
		},
	}
	return m
}

func detectMode(profile, repoDir, branch string) (mode string, canDirect bool, method string, manualCmd string) {
	pl := strings.ToLower(profile)
	branchFlag := ""
	if branch != "" && branch != "main" {
		branchFlag = " --branch " + branch
	}
	switch {
	case strings.Contains(pl, "apple"):
		return "apple", false, "cli-update", "kube-forge update --profile apple" + branchFlag
	case strings.Contains(pl, "full"):
		return "docker", false, "cli-update", "kube-forge update --profile full" + branchFlag
	case strings.Contains(pl, "lite+desktop") || inContainer():
		return "docker", false, "cli-update", "kube-forge update" + branchFlag
	case hasGitRepo(repoDir) && hasExec("git"):
		return "local-go", true, "git-hot-reload", "kube-forge update" + branchFlag
	default:
		return "standalone", false, "reload-banks", "kube-forge update" + branchFlag
	}
}

func inContainer() bool {
	if _, err := os.Stat("/.dockerenv"); err == nil {
		return true
	}
	if _, err := os.Stat("/run/.containerenv"); err == nil {
		return true
	}
	return false
}

func hasGitRepo(dir string) bool {
	if dir == "" {
		return false
	}
	fi, err := os.Stat(filepath.Join(dir, ".git"))
	return err == nil && (fi.IsDir() || fi.Mode().IsRegular())
}

func hasExec(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func fileExists(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && !fi.IsDir()
}

func envOr(k, fallback string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fallback
}

func gitShortSHA(ctx context.Context, dir string) (string, error) {
	cctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(cctx, "git", "-C", dir, "rev-parse", "--short=7", "HEAD")
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// Snapshot returns the current cached status without hitting the network.
func (m *Manager) Snapshot() Status {
	m.mu.RLock()
	defer m.mu.RUnlock()
	cp := m.status
	cp.Changelog = append([]ChangeEntry(nil), m.status.Changelog...)
	cp.Log = append([]string(nil), m.status.Log...)
	return cp
}

// Check queries GitHub for the latest commit/release on the configured branch (cached unless force=true).
func (m *Manager) Check(ctx context.Context, force bool) Status {
	if m.opts.Disabled {
		return m.Snapshot()
	}

	m.mu.RLock()
	fresh := !m.cachedAt.IsZero() && time.Since(m.cachedAt) < m.opts.CacheTTL
	busy := m.runningApply
	m.mu.RUnlock()
	if busy || (fresh && !force) {
		return m.Snapshot()
	}

	m.mu.Lock()
	if m.status.State == "idle" {
		m.status.State = "checking"
	}
	m.mu.Unlock()

	latestCommit, latestTitle, releaseURL, latestVer, changes, err := m.fetchRemoteInfo(ctx)

	m.mu.Lock()
	defer m.mu.Unlock()
	m.status.LastCheckedAt = time.Now().UTC().Format(time.RFC3339)
	if !m.runningApply && m.status.State == "checking" {
		m.status.State = "idle"
	}
	if err != nil {
		m.status.CheckError = err.Error()
		m.cachedAt = time.Now()
		return m.snapshotLocked()
	}
	m.status.CheckError = ""
	m.cachedAt = time.Now()

	if latestVer != "" {
		m.status.LatestVersion = latestVer
	} else {
		m.status.LatestVersion = m.status.CurrentVersion
	}
	if latestCommit != "" {
		m.status.LatestCommit = latestCommit
	}
	if latestTitle != "" {
		m.status.LatestTitle = latestTitle
	}
	if releaseURL != "" {
		m.status.ReleaseURL = releaseURL
	}
	m.status.Changelog = changes

	cur := strings.ToLower(m.status.CurrentCommit)
	lat := strings.ToLower(m.status.LatestCommit)
	verNewer := compareSemver(m.status.LatestVersion, m.status.CurrentVersion) > 0
	isNightly := strings.EqualFold(m.opts.Channel, "nightly") || strings.EqualFold(m.opts.Branch, "dev")
	shaChanged := cur != "" && lat != "" && !strings.HasPrefix(lat, cur) && !strings.HasPrefix(cur, lat)
	// Guard against GitHub API CDN lag right after a push/update where the remote branch
	// still reports an older ancestor commit than the build that is already running locally.
	if shaChanged && !verNewer && cur != "0000000" {
		m.mu.Unlock()
		behind := m.isRemoteOlderOrSame(ctx, cur, lat)
		m.mu.Lock()
		if behind {
			shaChanged = false
			m.status.LatestCommit = m.status.CurrentCommit
		}
	}
	// On stable releases, only prompt users when a newer semantic release version is published
	// so CI/docs/chore commits on main never spam "New Version Available — vX.Y.Z" popups.
	// Nightly/dev builds still track individual commits.
	m.status.UpdateAvailable = verNewer || (isNightly && shaChanged)
	switch {
	case cur == "0000000":
		m.status.UpdateAvailable = true
		m.status.UpdateReason = "preview"
	case verNewer:
		m.status.UpdateReason = "release"
	case isNightly && shaChanged:
		m.status.UpdateReason = "commit"
	default:
		m.status.UpdateReason = ""
	}
	if cur == "" && lat != "" && verNewer {
		m.status.UpdateAvailable = true
		m.status.UpdateReason = "release"
	}
	if m.status.UpdateAvailable && cur != "" && lat != "" {
		m.status.CompareURL = fmt.Sprintf("https://github.com/%s/compare/%s...%s", m.opts.Repo, cur, lat)
	} else if releaseURL != "" {
		m.status.CompareURL = releaseURL
	} else {
		m.status.CompareURL = fmt.Sprintf("https://github.com/%s/commits/%s", m.opts.Repo, m.opts.Branch)
	}
	return m.snapshotLocked()
}

func (m *Manager) snapshotLocked() Status {
	cp := m.status
	cp.Changelog = append([]ChangeEntry(nil), m.status.Changelog...)
	cp.Log = append([]string(nil), m.status.Log...)
	return cp
}

// Dismiss silences notifications for the given commit SHA until a newer update arrives.
func (m *Manager) Dismiss(sha string) Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.status.DismissedCommit = strings.TrimSpace(sha)
	return m.snapshotLocked()
}

// ReloadBanks triggers hot-reload of question banks without restarting kf-server.
func (m *Manager) ReloadBanks() (int, int, error) {
	if m.opts.OnReloadBanks == nil {
		return 0, 0, errors.New("bank reload callback not configured")
	}
	banks, qs, err := m.opts.OnReloadBanks()
	if err != nil {
		return 0, 0, err
	}
	m.mu.Lock()
	m.appendLogLocked(fmt.Sprintf("Hot-reloaded %d banks (%d questions)", banks, qs))
	m.mu.Unlock()
	return banks, qs, nil
}

// StartApply executes a safe, single-flight direct OTA update in local-go mode.
func (m *Manager) StartApply() (Status, error) {
	if !m.applyMu.TryLock() {
		return m.Snapshot(), errors.New("an update is already in progress")
	}
	m.mu.Lock()
	if !m.status.CanDirectApply {
		st := m.snapshotLocked()
		m.mu.Unlock()
		m.applyMu.Unlock()
		return st, fmt.Errorf("direct in-container rebuild is not available in %s mode; run: %s", m.status.Mode, m.status.ManualCommand)
	}
	m.runningApply = true
	m.status.State = "updating"
	m.status.Step = "Preparing update..."
	m.status.Error = ""
	m.status.Log = nil
	m.appendLogLocked("Starting direct OTA update on branch " + m.opts.Branch)
	st := m.snapshotLocked()
	m.mu.Unlock()

	go func() {
		defer func() {
			m.mu.Lock()
			m.runningApply = false
			m.mu.Unlock()
			m.applyMu.Unlock()
		}()
		if m.opts.ApplyMethodWebhook() {
			m.runWebhookUpdate(context.Background())
			return
		}
		m.runLocalGitUpdate(context.Background())
	}()

	return st, nil
}

func (o Options) ApplyMethodWebhook() bool {
	return o.WebhookURL != ""
}

func (m *Manager) runWebhookUpdate(ctx context.Context) {
	m.setStep("Triggering host auto-upgrade...", "POST "+m.opts.WebhookURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.opts.WebhookURL, bytes.NewBufferString(`{"action":"upgrade"}`))
	if err != nil {
		m.failApply(err)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	if tok := os.Getenv("KF_UPDATE_WEBHOOK_TOKEN"); tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	resp, err := m.client.Do(req)
	if err != nil {
		m.failApply(fmt.Errorf("host OTA webhook failed: %w", err))
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		m.failApply(fmt.Errorf("host OTA webhook returned HTTP %d", resp.StatusCode))
		return
	}
	m.mu.Lock()
	m.status.State = "restart-required"
	m.status.Step = "Host upgrade triggered — waiting for updated server to restart & auto-reload..."
	m.appendLogLocked("Host OTA upgrade accepted; browser will reload automatically once ready")
	m.mu.Unlock()
}

func (m *Manager) appendLogLocked(line string) {
	ts := time.Now().UTC().Format("15:04:05")
	m.status.Log = append(m.status.Log, fmt.Sprintf("[%s] %s", ts, line))
	if len(m.status.Log) > 60 {
		m.status.Log = m.status.Log[len(m.status.Log)-60:]
	}
}

func (m *Manager) setStep(step, logLine string) {
	m.mu.Lock()
	m.status.Step = step
	if logLine != "" {
		m.appendLogLocked(logLine)
	}
	m.mu.Unlock()
}

func (m *Manager) failApply(err error) {
	m.mu.Lock()
	m.status.State = "error"
	m.status.Step = "Update failed"
	m.status.Error = err.Error()
	m.appendLogLocked("ERROR: " + err.Error())
	m.mu.Unlock()
}

func (m *Manager) runLocalGitUpdate(ctx context.Context) {
	dir := m.opts.RepoDir
	branch := m.opts.Branch

	run := func(name string, args ...string) (string, error) {
		cctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
		defer cancel()
		cmd := exec.CommandContext(cctx, name, args...)
		cmd.Dir = dir
		var out, errb bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &errb
		err := cmd.Run()
		if err != nil {
			msg := strings.TrimSpace(errb.String())
			if msg == "" {
				msg = strings.TrimSpace(out.String())
			}
			if msg == "" {
				msg = err.Error()
			}
			return out.String(), fmt.Errorf("%s %s: %s", name, strings.Join(args, " "), msg)
		}
		return strings.TrimSpace(out.String()), nil
	}

	m.setStep("Checking working tree...", "Checking git working tree state")
	dirty, err := run("git", "status", "--porcelain")
	if err != nil {
		m.failApply(err)
		return
	}
	if strings.TrimSpace(dirty) != "" {
		// Allow untracked web/public or .data only; refuse modified tracked files.
		for _, ln := range strings.Split(dirty, "\n") {
			if len(ln) >= 2 && ln[:2] != "??" {
				m.failApply(errors.New("working tree has uncommitted changes; commit/stash them or run: " + m.status.ManualCommand))
				return
			}
		}
	}

	prevSHA, _ := run("git", "rev-parse", "--short=7", "HEAD")

	// Tag-cloned installs (install.sh / install.ps1 --branch vX.Y.Z) pin remote.origin.fetch to one tag,
	// so ensure branch refs exist and fetch explicitly into refs/remotes/origin/<branch>.
	m.setStep("Fetching latest changes...", fmt.Sprintf("Fetching origin/%s", branch))
	if refspecs, _ := run("git", "config", "--get-all", "remote.origin.fetch"); !strings.Contains(refspecs, "refs/heads/*") {
		_, _ = run("git", "config", "--add", "remote.origin.fetch", "+refs/heads/*:refs/remotes/origin/*")
	}
	remoteRef := "refs/remotes/origin/" + branch
	if _, err := run("git", "fetch", "--tags", "origin", "+refs/heads/"+branch+":"+remoteRef); err != nil {
		m.failApply(err)
		return
	}

	m.setStep("Applying fast-forward update...", fmt.Sprintf("Fast-forwarding to %s", remoteRef))
	curBranch, _ := run("git", "rev-parse", "--abbrev-ref", "HEAD")
	curBranch = strings.TrimSpace(curBranch)
	switch {
	case curBranch == "" || curBranch == "HEAD":
		// Detached HEAD (e.g. installed from release tag v0.7.1) — attach/fast-forward to target branch.
		if _, ancErr := run("git", "merge-base", "--is-ancestor", "HEAD", remoteRef); ancErr == nil {
			if _, err := run("git", "checkout", "-B", branch, remoteRef); err != nil {
				m.failApply(err)
				return
			}
		} else {
			if _, err := run("git", "branch", "-f", branch, remoteRef); err != nil {
				m.failApply(err)
				return
			}
			if _, err := run("git", "checkout", branch); err != nil {
				m.failApply(err)
				return
			}
		}
	case curBranch != branch:
		if _, err := run("git", "checkout", branch); err != nil {
			if _, bErr := run("git", "checkout", "-B", branch, remoteRef); bErr != nil {
				m.failApply(bErr)
				return
			}
		} else if _, err := run("git", "merge", "--ff-only", remoteRef); err != nil {
			m.failApply(err)
			return
		}
	default:
		if _, err := run("git", "merge", "--ff-only", remoteRef); err != nil {
			m.failApply(err)
			return
		}
	}

	newSHA, _ := run("git", "rev-parse", "--short=7", "HEAD")
	m.setStep("Validating question banks...", "Running scripts/validate_banks.py")
	pyBin := ""
	if hasExec("python3") {
		pyBin = "python3"
	} else if hasExec("python") {
		pyBin = "python"
	}
	if pyBin != "" && fileExists(filepath.Join(dir, "scripts", "validate_banks.py")) {
		if _, err := run(pyBin, "scripts/validate_banks.py"); err != nil {
			// Roll back cleanly to previous commit on validation failure.
			if prevSHA != "" {
				_, _ = run("git", "reset", "--hard", prevSHA)
			}
			m.failApply(fmt.Errorf("bank validation failed (rolled back to %s): %w", prevSHA, err))
			return
		}
	}

	diffFiles, _ := run("git", "diff", "--name-only", prevSHA+".."+newSHA)
	goChanged := false
	webChanged := false
	for _, f := range strings.Split(diffFiles, "\n") {
		f = strings.TrimSpace(f)
		if strings.HasPrefix(f, "cmd/") || strings.HasPrefix(f, "internal/") || f == "go.mod" {
			goChanged = true
		}
		if strings.HasPrefix(f, "web/") {
			webChanged = true
		}
	}

	if m.opts.OnReloadBanks != nil {
		m.setStep("Hot-reloading question banks...", "Reloading question banks into live server")
		if nb, nq, err := m.opts.OnReloadBanks(); err == nil {
			m.mu.Lock()
			m.appendLogLocked(fmt.Sprintf("Live banks updated: %d banks, %d questions", nb, nq))
			m.mu.Unlock()
		} else {
			m.failApply(fmt.Errorf("bank hot-reload failed: %w", err))
			return
		}
	}

	newVer := m.status.LatestVersion
	if raw, err := os.ReadFile(filepath.Join(dir, "VERSION")); err == nil {
		if v := strings.TrimSpace(string(raw)); v != "" {
			newVer = v
		}
	}

	if webChanged && hasExec("npm") && fileExists(filepath.Join(dir, "web", "package.json")) {
		m.setStep("Rebuilding Web UI...", "Running npm run build in web/")
		cctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
		cmd := exec.CommandContext(cctx, "npm", "run", "build")
		cmd.Dir = filepath.Join(dir, "web")
		var out, errb bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &errb
		err := cmd.Run()
		cancel()
		if err != nil {
			msg := strings.TrimSpace(errb.String())
			if msg == "" {
				msg = err.Error()
			}
			m.failApply(fmt.Errorf("web build failed: %s", msg))
			return
		}
		m.setStep("Web UI rebuilt.", "web/dist updated")
	}

	rebuiltServer := false
	if goChanged && hasExec("go") {
		m.setStep("Rebuilding server binary...", fmt.Sprintf("Building bin/kf-server (%s/%s)", newVer, newSHA))
		builtAt := time.Now().UTC().Format(time.RFC3339)
		ldflags := fmt.Sprintf(
			"-X kube-forge/internal/updater.DefaultVersion=%s -X kube-forge/internal/updater.DefaultCommit=%s -X kube-forge/internal/updater.DefaultChannel=%s -X kube-forge/internal/updater.DefaultBuiltAt=%s",
			newVer, newSHA, m.opts.Channel, builtAt,
		)
		if _, err := run("go", "build", "-ldflags="+ldflags, "-o", "bin/kf-server", "./cmd/kf-server"); err != nil {
			m.failApply(fmt.Errorf("rebuild failed: %w", err))
			return
		}
		rebuiltServer = true
	}

	m.mu.Lock()
	m.status.CurrentCommit = newSHA
	m.status.CurrentVersion = newVer
	m.status.UpdateAvailable = false
	m.status.Error = ""
	if rebuiltServer {
		m.status.State = "restart-required"
		m.status.Step = "Upgraded! Restarting live server automatically..."
		m.appendLogLocked(fmt.Sprintf("Updated %s -> %s — auto-restarting kf-server", prevSHA, newSHA))
		m.mu.Unlock()
		if m.opts.OnRestart != nil {
			go func() {
				time.Sleep(900 * time.Millisecond)
				m.opts.OnRestart()
			}()
		} else {
			go func() {
				time.Sleep(900 * time.Millisecond)
				target := filepath.Join(dir, "bin", "kf-server")
				if fileExists(target) && strings.HasSuffix(os.Args[0], "kf-server") {
					args := append([]string{target}, os.Args[1:]...)
					env := filteredEnv(os.Environ(), "KF_COMMIT", "KF_VERSION", "KF_BUILT_AT")
					_ = syscall.Exec(target, args, env)
				}
			}()
		}
		return
	}
	m.status.State = "updated"
	if webChanged {
		m.status.Step = "Upgraded UI & banks live! Reloading page..."
	} else {
		m.status.Step = "Upgraded live! All banks hot-reloaded."
	}
	m.appendLogLocked(fmt.Sprintf("Updated %s -> %s (ready)", prevSHA, newSHA))
	m.mu.Unlock()
}

func filteredEnv(env []string, dropKeys ...string) []string {
	out := make([]string, 0, len(env))
	for _, kv := range env {
		drop := false
		for _, k := range dropKeys {
			if strings.HasPrefix(kv, k+"=") {
				drop = true
				break
			}
		}
		if !drop {
			out = append(out, kv)
		}
	}
	return out
}

type ghCommitItem struct {
	SHA     string `json:"sha"`
	HTMLURL string `json:"html_url"`
	Commit  struct {
		Message string `json:"message"`
		Author  struct {
			Name string `json:"name"`
			Date string `json:"date"`
		} `json:"author"`
	} `json:"commit"`
}

type ghRelease struct {
	TagName string `json:"tag_name"`
	Name    string `json:"name"`
	HTMLURL string `json:"html_url"`
	Body    string `json:"body"`
}

func (m *Manager) fetchRemoteInfo(ctx context.Context) (commit, title, releaseURL, latestVer string, changes []ChangeEntry, err error) {
	base := m.opts.APIBaseURL
	repo := m.opts.Repo
	branch := m.opts.Branch

	// 1. Fetch recent commits on configured branch.
	commitsURL := fmt.Sprintf("%s/repos/%s/commits?sha=%s&per_page=8", base, repo, branch)
	var items []ghCommitItem
	if err = m.getJSON(ctx, commitsURL, &items); err != nil {
		return "", "", "", "", nil, err
	}
	if len(items) > 0 {
		commit = shortSHA(items[0].SHA)
		title = firstLine(items[0].Commit.Message)
		cur := strings.ToLower(m.opts.Commit)
		for _, it := range items {
			s := shortSHA(it.SHA)
			if cur != "" && (strings.HasPrefix(strings.ToLower(it.SHA), cur) || strings.HasPrefix(cur, strings.ToLower(s))) {
				// Stop once we reach the installed commit (after keeping at least 1 entry if head matches).
				if len(changes) > 0 {
					break
				}
			}
			t := firstLine(it.Commit.Message)
			changes = append(changes, ChangeEntry{
				SHA:    s,
				Title:  t,
				Author: it.Commit.Author.Name,
				Date:   it.Commit.Author.Date,
				URL:    it.HTMLURL,
				Kind:   classifyCommit(t),
			})
		}
	}

	// 2. Best-effort fetch latest GitHub release for semantic version & release URL (stable channel).
	if m.opts.Channel != "nightly" {
		var rel ghRelease
		if rErr := m.getJSON(ctx, fmt.Sprintf("%s/repos/%s/releases/latest", base, repo), &rel); rErr == nil {
			latestVer = strings.TrimPrefix(strings.TrimSpace(rel.TagName), "v")
			releaseURL = rel.HTMLURL
		}
	}
	return commit, title, releaseURL, latestVer, changes, nil
}

// isRemoteOlderOrSame checks GitHub's compare endpoint to prevent false update popups
// when GitHub's /commits CDN edge briefly lags behind a newly pushed/built commit.
func (m *Manager) isRemoteOlderOrSame(ctx context.Context, cur, lat string) bool {
	var cmp struct {
		Status string `json:"status"`
	}
	u := fmt.Sprintf("%s/repos/%s/compare/%s...%s", m.opts.APIBaseURL, m.opts.Repo, cur, lat)
	if err := m.getJSON(ctx, u, &cmp); err != nil {
		return false
	}
	return cmp.Status == "behind" || cmp.Status == "identical"
}

func (m *Manager) getJSON(ctx context.Context, rawURL string, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "kube-forge-ota/"+m.opts.Version)
	resp, err := m.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("update check HTTP %d from %s", resp.StatusCode, rawURL)
	}
	return json.NewDecoder(resp.Body).Decode(dst)
}

func shortSHA(sha string) string {
	if len(sha) > 7 {
		return sha[:7]
	}
	return sha
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return strings.TrimSpace(s[:i])
	}
	return s
}

func classifyCommit(msg string) string {
	l := strings.ToLower(msg)
	switch {
	case strings.HasPrefix(l, "fix"):
		return "fix"
	case strings.HasPrefix(l, "feat"):
		return "feat"
	case strings.HasPrefix(l, "perf"):
		return "perf"
	case strings.HasPrefix(l, "docs"):
		return "docs"
	case strings.HasPrefix(l, "test"):
		return "test"
	default:
		return "chore"
	}
}

func compareSemver(a, b string) int {
	pa := parseSemver(a)
	pb := parseSemver(b)
	for i := 0; i < 3; i++ {
		if pa[i] > pb[i] {
			return 1
		}
		if pa[i] < pb[i] {
			return -1
		}
	}
	return 0
}

func parseSemver(s string) [3]int {
	s = strings.TrimPrefix(strings.TrimSpace(s), "v")
	if i := strings.IndexAny(s, "-+"); i >= 0 {
		s = s[:i]
	}
	var out [3]int
	parts := strings.Split(s, ".")
	for i := 0; i < len(parts) && i < 3; i++ {
		var n int
		for _, r := range parts[i] {
			if r >= '0' && r <= '9' {
				n = n*10 + int(r-'0')
			} else {
				break
			}
		}
		out[i] = n
	}
	return out
}
