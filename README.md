<p align="center">
  <img src="assets/banner.png" alt="kube-forge — Kubernetes Certification Simulator" width="100%" />
</p>

<h1 align="center">kube-forge</h1>

<p align="center">
  An independent, greenfield Kubernetes certification simulator built for fast local execution (including 8 GB laptops), native Apple Silicon containers, and zero-install browser WASM — featuring real live-cluster incident labs, 20 Capstone SEV-1 multi-fault outages, live file diffing, skill trees, SRS, chaos drills, per-user OTA updates, and declarative parallel grading.
</p>

<p align="center">
  <a href="https://github.com/WhoisMonesh/kube-forge/actions/workflows/ci.yml"><img alt="CI" src="https://img.shields.io/github/actions/workflow/status/WhoisMonesh/kube-forge/ci.yml?branch=main&style=flat-square&label=CI" /></a>
  <a href="https://github.com/WhoisMonesh/kube-forge/releases"><img alt="Release" src="https://img.shields.io/github/v/release/WhoisMonesh/kube-forge?style=flat-square&label=release&color=2563eb" /></a>
  <a href="https://whoismonesh.github.io/kube-forge/"><img alt="WASM Nightly" src="https://img.shields.io/badge/try%20live-WASM%20nightly-0ea5e9?style=flat-square" /></a>
  <img alt="Go stdlib" src="https://img.shields.io/badge/Go-zero%20external%20deps-00ADD8?style=flat-square&logo=go&logoColor=white" />
  <img alt="Questions" src="https://img.shields.io/badge/questions-248%20(168%20labs%20%2B%2080%20MCQs)-10b981?style=flat-square" />
  <img alt="Tracks" src="https://img.shields.io/badge/tracks-CKA%20%7C%20CKAD%20%7C%20CKS%20%7C%20KCNA%20%7C%20KCSA%20%7C%20CAPSTONE-3b82f6?style=flat-square" />
  <img alt="License" src="https://img.shields.io/badge/license-Apache--2.0-slate?style=flat-square" />
</p>

> **Try instantly in your browser (zero install, zero Docker):** Open the **[WASM Nightly build](https://whoismonesh.github.io/kube-forge/)** (`dev` branch) powered by **Tabernetes** + a built-in client-side virtual filesystem/shell, real pure-JS SHA-256/MD5, behavioral grading, 3-tier hints, live diff, and a Cloudflare Worker CORS registry mirror (`deploy/wasm-registry-mirror/`).

## Exam Banks (248 Original Questions)

Every bank has domain weights summing to 100%, verified `docs[]` links, a built-in exam cheat sheet (`tips.md`), aligned `weight == sum(checks.json.points)`, and **3-tier progressive hints** (`Where to look` → `How to inspect` → `Fix strategy`). All **168 hands-on labs** pass strict **3-phase verification** in CI (`pre-check fails → solution executes cleanly → post-check passes 100%`) with zero heredoc solutions, zero synthetic drift tokens, and zero duplicates.

| Bank | Track | Pool | Exam Draw | Duration / Mastery | Pass | Format |
|---|---|---|---|---|---|---|
| `cka-lite` | **CKA** | **69** tasks *(65 live-cluster + 4 file/policy)* | 16 | 120m / 60m | 66% | Hands-on (`k8s 1.34`, Gateway API) |
| `ckad-lite` | **CKAD** | **21** tasks *(all 21 live-cluster)* | 16 | 120m / 60m | 66% | Hands-on (`k8s 1.34`, Gateway API) |
| `cks-lab` | **CKS** | **58** tasks *(38 live-cluster + 20 file/policy)* | 16 | 120m / 60m | 67% | Hands-on (`k8s 1.34`, Falco, Trivy) |
| `capstone-incidents` | **CAPSTONE** | **20** SEV-1 multi-fault outages | 10 | 120m / 60m | 70% | Multi-file chained incident labs |
| `kcna-original` | **KCNA** | **40** MCQs | 40 | 60m / 30m | 75% | Multiple-choice |
| `kcsa-original` | **KCSA** | **40** MCQs | 40 | 60m / 30m | 75% | Multiple-choice |
| **Total** | **6 banks** | **248 original** *(168 labs + 80 MCQs)* | — | — | — | **168 hands-on labs + 80 MCQs** |

## What's New in `v0.8.0`

- **Strict Single-Lab Isolation on Local `k3s` & Fast Cleanup:** Sessions, sprints, and task switches wipe prior non-system namespaces (plus leftover cluster-scoped `PV`, custom `StorageClass`, and non-system `PriorityClass` objects) and seed **only the active lab**. Parallel pod force-deletion (`--grace-period=0 --force`) removes 30s stuck `Terminating` delays, and `savedQResults` keeps solved task grades credited across switches.
- **148/148 Live Labs & 12 Capstone Workload Labs on Real `k3s`:** Removed all 46 `python3` dependencies from solutions, fixed real-cluster edge cases across CKA/CKAD/CKS (incl. `--subresource=log|exec` and strategic merge patches), added 5 new incident-style CKAD tasks (`q17–q21`), and wired live namespace + broken workload seeding for all 12 workload/namespace Capstone labs.
- **Scoped File Inspector & Always-Visible GitHub Issue Reporting:** `FileEditorModal` and the `Δ` **Lab Files** modal show strictly the active lab's files (hiding `Inspect File` on pure live-`kubectl` tasks). Replaced `+ Create Lab` with **`Report Issue on GitHub`** (`ReportIssueModal.tsx`, `GET /api/issues/status`, `POST /api/issues/report`), placed right at the top of every lab and MCQ (`⚑ Report Issue`) in both training and exam modes.
- **Unified Pure-Browser WASM Runtime (`dev`):** Lightweight built-in `tab-1` pod runtime in Tabernetes with Gateway API CRDs, unified `Terminal (Real K8s)` pane, hardened Cloudflare Worker CORS registry mirror v1.2, and zero GitHub OTA 403s.
- **Installer & One-Click Updater Reliability:** Interactive menus on macOS/Linux/Windows, Colima auto-start & standalone `docker-compose` fallback, stable `hostname: k3s` with stale node pruning, active-checkout `register-protocol.sh`, and full protocol/topology cleanup in `uninstall.sh` & `uninstall.ps1`.

### Also Included (since `v0.7.1`)

- **20 Capstone SEV-1 Multi-Fault Outages (`banks/capstone-incidents/`):** Chained multi-file/multi-resource incidents covering Gateway API/TLS, CoreDNS loops, NetworkPolicy blackholes, static-pod/cert recovery, kubelet systemd units, etcd encryption, RBAC escalation, audit/Falco blindspots, container escape hardening, StatefulSet/PVC recovery, Helm/Kustomize drift, ResourceQuota/OOM, HPA thrash, and Prometheus/Alertmanager/Fluent Bit pipelines.
- **Behavioral & Format-Aware Grading Engine (`internal/grader/behavioral.go`):** Pure Go stdlib checks for `regex_match`, `json_key`, `yaml_key` (indentation-aware dot paths with array indices), `ini_value` / `systemd_directive`, `command_exit`, and `tcp_listen` — with `absent: true` and `minLines` anti-stub integrity checks.
- **Live File Inspector, Unified Diff & `Δ N changed`:** Baseline snapshots captured on start/reset/re-seed (`internal/diff/diff.go`), **`View | Edit | Diff vs Initial`** modal with color-coded unified diff and **Save & Re-check**, plus a clickable **`Δ N changed`** header pill.
- **3-Tier Progressive Hints:** Every single hands-on lab (168/168) guides you cleanly from **Where to look** → **How to inspect** → **Fix strategy** without spoiling the verbatim fix.
- **Global Modals, Settings & Custom Lab Builder:** `⌘K` Command Palette, `⚙ Settings` (Guided Practice / Strict Exam presets, feature toggles, terminal font size slider, Dark/Light theme, Export/Import Notes & Bookmarks, **Check for Updates**), and **`+ Create Lab`** (`.kubeforge-lab.json` builder in `localStorage`) accessible in every view.
- **Skill Trees, SRS, Live Topology SVG & Chaos Drills:** Chronological streak-based Spaced Repetition (`1d → 3d → 7d → 14d → 30d`), Career Skill Trees with downloadable `kube-forge-certificate.svg`, interactive **Topology SVG** with one-click **Chaos Fault Drills & Heal All**, plus `deploy/topology/` Docker stack (`./kf topology-up|topology-down|topology-status`).
- **Per-Lab Animated Topology & Chaos Studio (`LabTopologyStudio.tsx`):** Built right into every active hands-on lab — shows real **Broken → Fixing → Started** lifecycle animations driven by live checks, pods, and events; **`Before (Broken)` / `Live State` / `After Fix`** toggle; **`Flow` / `Blast Radius` / `Startup Order`** layers; hop-by-hop **`▶ Trace Request`**; 3-column **What Is Broken / Work On Fix / Started After Fix** storyboard; node deep-dive inspector with File Inspector jump; real `kubectl` chaos inject/heal for all 8 drills; MTTR clock; incident timeline; and SVG export.
- **SRE Operations Hub (`⚡ SRE Hub`):** 10 enterprise upgrades on both `main` and `dev` WASM — Multi-Cluster Context Switching, Live Streaming Cluster Watch SSE, Side-by-Side **Actual vs. Expected** diffs on Results, Security Events (Falco/Audit/PSA), 5 Timed Domain Sprints, Persistent Exam Snapshots & Resume, Offline `kubectl explain` / Schema Explorer, Custom Bank Pack Validator, client-side **Anki (`.tsv`) & CSV** SRS export, and Collaborative War-Room leaderboards.
- **Browser WASM Live Cluster Parity (`dev`):** Registers `GatewayClass`, `Gateway`, and `HTTPRoute` CRDs inside **Tabernetes**, runs real `1/1 Running` pods via the Cloudflare Worker CORS mirror, syncs edits two ways between File Inspector and the Tabernetes shell, and seeds **16/16** CKA, CKAD, and CKS scenarios cleanly.
- **Session QoL:** Exact Pause/Resume timer (`pausedAtRef = Date.now()`), **Export PIR (.md)** Post-Incident Review on Results, and **Retry Failed (N) · Fresh Names**.
- **Per-User OTA Update System (`main` + `dev` WASM):** Detects both GitHub Releases semver and branch commits (with direct browser fallback), per-user `localStorage` **Remind Me Later (30m)** and **Skip This Version**, 60s poll + tab focus checks, and a persistent floating **`↑ Update vX.Y.Z`** pill.

See [CHANGELOG.md](CHANGELOG.md) for full release notes.

## Quickstart

### One-command install & launch (macOS / Linux / Windows)

**macOS & Linux (interactive menus: branch/channel · OrbStack / Colima / Docker Desktop / Apple `container` · updater handler · launch mode):**
```bash
curl -fsSL https://raw.githubusercontent.com/WhoisMonesh/kube-forge/main/scripts/install.sh | bash
```

**Windows (PowerShell — interactive menus: branch/channel · Docker Desktop / Rancher Desktop / Podman Desktop · updater handler · launch mode):**
```powershell
irm https://raw.githubusercontent.com/WhoisMonesh/kube-forge/main/scripts/install.ps1 | iex
```

**Package managers (Homebrew on macOS/Linux · Scoop on Windows):**
```bash
# macOS / Linux (Homebrew)
brew install WhoisMonesh/tap/kube-forge

# Windows (Scoop)
scoop bucket add whoismonesh https://github.com/WhoisMonesh/scoop-bucket
scoop install kube-forge
```

<details>
<summary>Standalone release bundles, checksums &amp; macOS Gatekeeper notice</summary>

Download `kube-forge-v0.8.0-{os}-{arch}.tar.gz` (or `.zip` on Windows) from [GitHub Releases](https://github.com/WhoisMonesh/kube-forge/releases):
```bash
tar -xzf kube-forge-v0.8.0-darwin-arm64.tar.gz
cd kube-forge-v0.8.0-darwin-arm64
./bin/kf-server
```

**Verify SHA-256 checksums:**
- macOS: `shasum -a 256 -c SHA256SUMS.txt --ignore-missing`
- Linux: `sha256sum -c SHA256SUMS.txt --ignore-missing`
- Windows: `Get-FileHash .\kube-forge-v0.8.0-windows-amd64.zip -Algorithm SHA256`

**macOS Gatekeeper notice:** For unsigned browser-downloaded binaries, clear the quarantine attribute and ad-hoc sign:
```bash
xattr -d com.apple.quarantine ./bin/kf-server
chmod +x ./bin/kf-server
codesign --force --sign - ./bin/kf-server
```

</details>

### One-command cleanup / uninstall

**macOS & Linux:**
```bash
curl -fsSL https://raw.githubusercontent.com/WhoisMonesh/kube-forge/main/scripts/uninstall.sh | bash
```
**Windows (PowerShell):**
```powershell
irm https://raw.githubusercontent.com/WhoisMonesh/kube-forge/main/scripts/uninstall.ps1 | iex
```

### Validate, test, smoke check & run locally

```bash
python3 scripts/validate_banks.py   # 6 banks, 248 questions, 0 heredocs, 3-tier hints, weights aligned
go test -count=1 ./internal/...     # unit + 3-phase verification for all 168 hands-on labs
./kf build                          # builds bin/kf-server with version/commit ldflags
python3 scripts/smoke_check.py      # live HTTP smoke test (roadmaps, srs, topology, diff, chaos)
./kf dev                            # auto-detects KUBECONFIG, rebuilds stale web/dist, picks free port
./kf dev --test-ota                 # preview OTA "New Version Available" modal locally
```

### Run with a cluster or topology stack

```bash
./kf up                 # lite profile (k3s + Gateway API + xterm.js + noVNC Firefox)
./kf up --profile apple # native Apple Silicon macOS 26+ container CLI
./kf up --profile full  # multi-node kind + noVNC desktop
./kf topology-up        # multi-service gateway/app/postgres/prometheus compose stack
./kf update             # fast-forward OTA update with bank validation & rollback
```

## Repo layout

```text
kube-forge/
├── VERSION                     # Current version (0.8.0)
├── CHANGELOG.md                # Release changelog
├── assets/                     # banner.svg & rendered 1280×420 banner.png
├── cmd/                        # kf-server, kf-proxy, kf-opener
├── internal/
│   ├── bank/                   # Bank loader, runtime/ vs private/ split, seeded renderer
│   ├── diff/                   # Baseline snapshots, unified diff, safe file I/O
│   ├── draw/                   # Deterministic stratified + adaptive sampler
│   ├── grader/                 # Parallel worker pool + K8s + behavioral (YAML/JSON/INI/regex/TCP) grader
│   ├── history/                # Attempt ledger (Training/Mastery/Exam), failedIds, SRS scheduler
│   ├── session/                # State machine, timer, retry-seed tracking
│   ├── updater/                # Release semver + commit OTA updater & hot-reload
│   ├── docsproxy/              # Allow + deny-override docs proxy
│   ├── terminal/               # Pure-Go RFC 6455 WebSocket PTY bridge
│   └── server/                 # Core routes + parity.go (diff, SRS, roadmaps, topology, chaos)
├── banks/                      # 6 original banks (cka-lite, ckad-lite, cks-lab, capstone-incidents, kcna-original, kcsa-original)
├── deploy/                     # k3s, apple, full, topology, desktop, proxy, server, certs, cks, wasm-registry-mirror
├── scripts/                    # validate_banks.py, smoke_check.py, ui_smoke.mjs, install/uninstall, ota-watch.sh
├── web/                        # Code-split React + TypeScript + Vite + xterm.js SPA
└── kf                          # CLI launcher
```

## License & Trademarks

Licensed under the [Apache License 2.0](LICENSE). All code and question banks are 100% original and independent. Not affiliated with CNCF, The Linux Foundation, or PSI.
