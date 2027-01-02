# Changelog

## v0.8.0 — 2027-01-02

### Highlights
- **6 original exam banks / 248 questions (168 hands-on labs + 80 MCQs):**
  - **20 Capstone SEV-1 Outages (`capstone-incidents`)**, **69 CKA**, **21 CKAD** (5 new incident-style tasks `q17–q21` via PR #3), **58 CKS**, **40 KCNA**, **40 KCSA**.
- **Strict Single-Lab Isolation on Local `k3s` & Fast Cleanup:**
  - Starting a session, sprint, or switching tasks via `PUT /api/session/focus` wipes prior non-system namespaces plus leftover cluster-scoped `PV`, non-`local-path` `StorageClass`, and non-`system-*` `PriorityClass` resources and seeds **only the active lab**.
  - Parallel pod force-deletion (`--grace-period=0 --force` after marking namespaces `Terminating`) eliminates 30s stuck `Terminating` delays when switching labs, and `handleReset` guards its async wipe against racing a fresh session start.
  - Preserves solved task grades in `savedQResults` across task switches so `Check All` and `End & Grade` still credit completed labs.
- **Full Real-Kubernetes Parity Across All 148 Live Labs & 12 Capstone Workload Labs:**
  - Removed all **46** `python3` dependencies from `banks/**/solution.md` (converted to pure `kubectl`/JSON/shell commands) and eliminated invalid literal newlines and heredocs.
  - Fixed real-cluster edge cases across `cka-lite` (`q06`, `q07`, `q21`, `q22`, `q40`, `q53`, `q60`, `q61`, `q68`), `ckad-lite` (`q03`, `q14`, `q15`, `q18`), and `cks-lab` (`q24`, `q25`, `q31`, `q32`), including RBAC `--subresource=log|exec` grading and strategic merge patches.
  - Added live `k3s` namespace and broken workload seeding to all 12 workload/namespace Capstone labs (`cap01`, `cap02`, `cap04`, `cap08`, `cap09`, `cap11`, `cap12`, `cap13`, `cap14`, `cap16`, `cap17`, `cap18`), keeping control-plane file-only labs clean.
  - Verified **148/148** live labs pass against real `k3s` v1.34.1 and **20/20** Capstone labs seed cleanly.
- **Scoped File Inspector & Always-Available GitHub Issue Reporting:**
  - Scoped `FileEditorModal` and the `Δ` **Lab Files** modal strictly to the active lab's files from `question.md` (removed unrelated `All files` mixing and cross-lab fallbacks); hides `Inspect File` on pure live-`kubectl` tasks.
  - Replaced `+ Create Lab` with a full **Report Issue on GitHub** modal (`ReportIssueModal.tsx`, `GET /api/issues/status`, `POST /api/issues/report`, `.github/ISSUE_TEMPLATE/lab_bug.md`) with toggleable diagnostics, console error buffer, Markdown copy, pre-filled GitHub issue URL, and direct `gh` submission.
  - Placed **`⚑ Report Issue`** directly in the top question strip (`q-strip`) above every hands-on lab and MCQ in both **training** and **exam** modes.
- **Zero-Install Pure-Browser WASM Runtime (Tabernetes + Cloudflare Mirror v1.2):**
  - Runs the real Kubernetes control plane + lightweight built-in `tab-1` pod runtime in the browser (`pods: true`, `node: false` by default) with a unified `Terminal (Real K8s)` pane and Gateway API CRD support.
  - Hardened the Cloudflare Worker CORS registry mirror to v1.2 (retries, Cache API, localhost CORS) and eliminated browser GitHub OTA 403s via Pages `version.json`.
  - Added full client-side parity for Topology & Chaos Studio drills, Retry Failed Tasks, Anki/CSV SRS export, and SRE Operations Hub features.
- **Per-Lab Animated Topology & Chaos Studio + 10 SRE Hub Upgrades:**
  - Interactive per-lab Broken/Fixing/Started lifecycle graph, Before/Live/After modes, Blast Radius, Startup Order, Request Trace, live pod/check bindings, 8 Chaos Fault drills, and SVG export.
  - Added multi-cluster context switching, SSE events, results diff, security events, timed sprints, persistent snapshots/resume, explain view, packs, Anki/CSV export, and war room.
- **Installer & One-Click Updater Reliability:**
  - Interactive selection menus across macOS, Linux & Windows (`install.sh` / `install.ps1`), Colima auto-start & standalone `docker-compose` fallback, stale `k3s` node auto-pruning with stable `hostname: k3s`, and `register-protocol.sh` fix to invoke the active checkout's `kf` directly.
  - One-click `kube-forge://update` Terminal launch, detached-HEAD update support, and fixed false self-update modals in WASM.

## v0.7.1 — 2026-12-30

### Highlights
- **6 original exam banks / 243 questions (163 hands-on labs + 80 MCQs):**
  - Added **`banks/capstone-incidents/`** — **20** chained multi-file/multi-resource SEV-1 production outage simulations spanning Traffic & Gateway, Control Plane & Node Recovery, RBAC & Zero-Trust, Storage & Stateful Recovery, and Observability/Quota/Autoscaling.
  - Upgraded ALL **143** existing hands-on labs to **3-tier progressive hints** (`Where to look` → `How to inspect` → `Fix strategy`).
  - Aligned `exam.json` `weight == sum(checks.json.points)` across **100%** of hands-on labs (fixed 56 mismatches).
  - Passed strict **3-phase CI verification** across all **163/163** hands-on labs and alternate-seed template checks (`a1b2c3`, `deadbe`).
- **Behavioral & Format-Aware Grading Engine (`internal/grader/behavioral.go`):**
  - Added pure Go stdlib checks: `regex_match`, `json_key`, `yaml_key` (indentation-aware dot paths with array indices), `ini_value` / `systemd_directive`, `command_exit`, and `tcp_listen`, with `absent` and `minLines` anti-stub protection.
- **Live File Inspector, Unified Diff & `Δ N changed` (`internal/diff/diff.go`, `FileEditorModal.tsx`):**
  - Baseline snapshot tracking across start/reset/re-seed, `GET /api/system/file`, `PUT /api/system/file`, `GET /api/system/file/diff`, `GET /api/system/diff-summary`.
  - **View | Edit | Diff vs Initial** tabs with color-coded unified diff and **Save & Re-check**.
- **Global Modals, Settings & Custom Lab Builder:**
  - `CommandPaletteModal` (`⌘K`), `SettingsModal` (`⚙ Settings`: Guided/Strict presets, feature toggles, terminal font size slider, Dark/Light theme, Export/Import Notes & Bookmarks, **Check for Updates**), and **`+ Create Lab`** Custom Lab Builder (`.kubeforge-lab.json`).
  - Exact Pause/Resume timer (`pausedAtRef = Date.now()`) and **Export PIR (.md)** Post-Incident Review on Results.
- **Skill Trees, Spaced Repetition (SRS), Topology SVG & Chaos Drills:**
  - Chronological streak-based SRS scheduler (`1d → 3d → 7d → 14d → 30d`, `GET /api/srs/due`).
  - Career Skill Trees (`GET /api/roadmaps`) with downloadable `kube-forge-certificate.svg`.
  - Live interactive **Topology SVG** + one-click **Chaos Fault Drills & Heal All** (`GET /api/topology`, `POST /api/chaos/inject`, `POST /api/chaos/heal`).
  - Multi-service Docker stack in `deploy/topology/` (`./kf topology-up|topology-down|topology-status`).
- **Per-User OTA Update System (`internal/updater/`, `otaUser.ts`, `UpdateBanner.tsx`):**
  - Checks both GitHub Releases semver and branch commits (`updateReason: release | commit | preview`) with direct browser fallback.
  - Per-user `localStorage` snooze (**Remind Me Later (30m)**) and **Skip This Version**, 60s poll + `focus` + `visibilitychange`, and persistent bottom-right **`↑ Update vX.Y.Z`** floating pill.
- **CI & Automated Standalone Releases:**
  - Added `scripts/smoke_check.py`, `scripts/ui_smoke.mjs`, upgraded `.github/workflows/ci.yml`, added `.github/workflows/release.yml` publishing standalone `.tar.gz`/`.zip` bundles + raw binaries + `SHA256SUMS.txt` + macOS Gatekeeper notice.
  - Vite `manualChunks` code-splitting (`index.js` down to ~102 kB, zero >500 kB warnings).

## v0.5.0 — 2026-12-29
- Live-cluster lab conversion across CKA/CKAD/CKS, Retry Failed Tasks (fresh names & namespaces), Training history recording, direct OTA updates, Apple `container` support, Cloudflare Worker CORS registry mirror for Tabernetes WASM.

## v0.4.0 — 2026-12-28
- Automated installers/uninstallers for macOS, Linux, and Windows, Homebrew tap & Scoop bucket support, 220 original tasks.
