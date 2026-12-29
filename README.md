<p align="center">
  <img src="assets/banner.png" alt="kube-forge — Kubernetes Certification Simulator" width="100%" />
</p>

<h1 align="center">kube-forge</h1>

<p align="center">
  An independent, greenfield Kubernetes certification simulator built for fast local execution (including 8 GB laptops), native Apple Silicon containers, and zero-install browser WASM — featuring real live-cluster incident labs, anti-memorization parameterized exams, true answer-key separation, and declarative parallel grading.
</p>

<p align="center">
  <a href="https://github.com/WhoisMonesh/kube-forge/actions/workflows/ci.yml"><img alt="CI" src="https://img.shields.io/github/actions/workflow/status/WhoisMonesh/kube-forge/ci.yml?branch=main&style=flat-square&label=CI" /></a>
  <a href="https://github.com/WhoisMonesh/kube-forge/releases"><img alt="Release" src="https://img.shields.io/github/v/release/WhoisMonesh/kube-forge?style=flat-square&label=release&color=2563eb" /></a>
  <a href="https://whoismonesh.github.io/kube-forge/"><img alt="WASM Nightly" src="https://img.shields.io/badge/try%20live-WASM%20nightly-0ea5e9?style=flat-square" /></a>
  <img alt="Go stdlib" src="https://img.shields.io/badge/Go-zero%20external%20deps-00ADD8?style=flat-square&logo=go&logoColor=white" />
  <img alt="Questions" src="https://img.shields.io/badge/questions-223%20(143%20labs%20%2B%2080%20MCQs)-10b981?style=flat-square" />
  <img alt="Tracks" src="https://img.shields.io/badge/tracks-CKA%20%7C%20CKAD%20%7C%20CKS%20%7C%20KCNA%20%7C%20KCSA-3b82f6?style=flat-square" />
  <img alt="License" src="https://img.shields.io/badge/license-Apache--2.0-slate?style=flat-square" />
</p>

> **Try instantly in your browser (zero install, zero Docker):** Open the **[WASM Nightly build](https://whoismonesh.github.io/kube-forge/)** (`dev` branch) powered by **Tabernetes** — a real upstream Kubernetes control plane running in WebAssembly with a built-in CORS registry mirror (`deploy/wasm-registry-mirror/`) so `nginx`, `busybox`, and `alpine` pods pull and run right in your tab.

## Exam Banks (223 Original Questions)

Every bank has domain weights summing to 100%, verified `docs[]` links, and a built-in exam cheat sheet (`tips.md`). All **143 hands-on labs** pass strict **3-phase verification** in CI (`pre-check fails → solution executes cleanly → post-check passes 100%`) with zero heredoc solutions and zero duplicate titles/prompts.

| Bank | Track | Pool | Exam Draw | Duration / Mastery | Pass | Format |
|---|---|---|---|---|---|---|
| `cka-lite` | **CKA** | **69** tasks *(65 live-cluster + 4 file/policy)* | 16 | 120m / 60m | 66% | Hands-on (`k8s 1.34`, Gateway API) |
| `ckad-lite` | **CKAD** | **16** tasks *(all 16 live-cluster)* | 16 | 120m / 60m | 66% | Hands-on (`k8s 1.34`, Gateway API) |
| `cks-lab` | **CKS** | **58** tasks *(38 live-cluster + 20 file/policy)* | 16 | 120m / 60m | 67% | Hands-on (`k8s 1.34`, Falco, Trivy) |
| `kcna-original` | **KCNA** | **40** MCQs | 40 | 60m / 30m | 75% | Multiple-choice |
| `kcsa-original` | **KCSA** | **40** MCQs | 40 | 60m / 30m | 75% | Multiple-choice |
| **Total** | **5 tracks** | **223 original** *(143 labs + 80 MCQs)* | — | — | — | **119 live-cluster incidents + 24 file/policy + 80 MCQs** |

## Highlights

- **Real live-cluster incident labs:** 119 live-cluster troubleshooting and hardening scenarios across `cka-lite`, `ckad-lite`, and `cks-lab` (plus 24 authentic file/policy security labs) — multi-fault flagship scenarios, real `NetworkPolicy` behavioral checks, Gateway API routing, and real admin workflows (`kubectl` patch/set/scale/apply, zero `cat <<'EOF'` heredocs).
- **Retry Failed Tasks (Fresh Names & Namespaces):** After any attempt, click **`Retry Failed (N) · Fresh Names`** on the Results screen (or **`Retry (N)`** in Attempt History) to re-run only the exact tasks you missed with a brand-new random seed guaranteed to generate different namespaces and resource names — testing understanding, not memorization.
- **Direct OTA Updates & Bank Hot-Reload:** Built-in **New Version Available** auto-popup modal with commit changelog (`internal/updater`), local Go self-rebuild/self-restart, `./kf update` CLI, optional host auto-updater (`scripts/ota-watch.sh`), and service-worker + `version.json` OTA updates on the browser WASM nightly.
- **Native Apple `container` support (macOS 26+ Apple Silicon):** Runs the full simulator — Kubernetes cluster, `kf-proxy`, `kf-desktop` (`XFCE4` + `noVNC` + `Firefox ESR`), and `kf-server` — natively via `./kf up --profile apple` with **zero Docker or OrbStack required**.
- **Pure-browser WASM Nightly (`dev` branch):** Zero-install mode at [whoismonesh.github.io/kube-forge](https://whoismonesh.github.io/kube-forge/) with auto-booted Tabernetes control plane, `HTTPRoute` CRD auto-registration, client-side history/export, Retry Failed Tasks, and a Cloudflare Worker CORS registry mirror (`mirror.gcr.io` → `public.ecr.aws/docker` → `registry-1.docker.io`).
- **Full desktop & terminal UX:** Built-in `xterm.js` PTY terminal with resize support, live **`Cluster`** overview tab (non-system Pods, Services, Warning Events, Pod Logs, Nodes API, search/namespace filters), and containerized **XFCE4 + Xvnc + noVNC + Firefox ESR** desktop locked behind `kf-proxy`.
- **Internal docs opener (`kf-opener`):** Every hands-on question includes official `docs[]` links that open straight inside VNC Firefox — blocked domains (`discuss.kubernetes.io`, `slack.k8s.io`, `kubernetes.io/blog/*`, `stackoverflow.com`) are enforced by `kf-proxy`.
- **Seeded anti-memorization & clean resets:** Deterministic 6-hex-char seed rendering (`{{.namespace}}`, `{{.app}}`, `{{.replicas}}`, etc.), replayable seeds, adaptive weak-domain boosting, automatic non-system namespace cleanup on session start/reset/delete, and Training-mode **`Reset Task`** (`POST /api/questions/{id}/reset`).
- **Exam fidelity:** Untimed **Training**, half-time **Mastery**, and full-length **Exam** modes with 5-minute warning, auto-submit/grade at `0:00`, flag-for-review, persistent bookmarks, local scratchpad notes, Command Palette (`Cmd/Ctrl+K`), keyboard shortcuts (`[`, `]`, `f`, `t`, `?`), parallel **`Check All`**, and Markdown report export (`.md`).
- **Progress, analytics & observability:** **Training, Mastery, and Exam** attempts are all recorded locally (`history.json`) with inline SVG score trend chart, pass streak, weakest-domain recommendations, **Export / Import JSON**, and a live **`kf-proxy` audit feed**.
- **Corporate proxy, VPN & custom CA support:** Built-in `HTTP_PROXY`/`HTTPS_PROXY`, `KF_EXTRA_CA_CERT=/path/to/ca.crt`, and `KF_CURL_INSECURE=1` support across all Docker images and compose profiles.

## What's different from traditional simulators

| Capability | Classic approach | `kube-forge` |
|---|---|---|
| **Runtime footprint** | DinD + 2–5 `kind` nodes + desktop (9–16 GB RAM) | **Lite-first:** `k3s` + browser `xterm.js` PTY + optional `noVNC` (~1–3 GB RAM). Also supports **Apple `container`**, **`full` (`kind`)**, and **zero-install browser WASM**. |
| **Questions** | Static names & namespaces per question | **Seeded parameterized templates** (`{{.namespace}}`, `{{.app}}`, `{{.replicas}}`, `{{.port}}`, etc.) — deterministic from a 6-hex-char seed. |
| **Retrying missed labs** | Re-run the exact same static task | **Retry Failed (Fresh Names):** Keeps only missed task IDs and guarantees a fresh seed with new namespaces & resource names. |
| **Answer-key boundary** | Single `/banks` mount (solutions readable inside candidate shell) | **Split layout:** `runtime/` (`setup.sh` + public fixtures only) vs. `private/` (`solution.md`, `hints.md`, `checks.json`) — `private/` is never mounted in candidate containers. |
| **Grading engine** | Serial Bash scripts over SSH | **Parallel worker-pool grader** supporting **declarative typed assertions** (`checks.json`) with partial credit + behavioral Bash checks (`NetworkPolicy`, probes, etc.). |
| **Lab quality gates** | Manual spot-checks | **Strict 3-phase CI verification** across all 143 hands-on labs (fail → solve → 100% pass) + zero-heredoc & zero-duplicate validators. |
| **Ingress / Routing** | Retired `ingress-nginx` | **Gateway API** (`GatewayClass`, `Gateway`, `HTTPRoute`). |
| **Security tracks** | CKA/CKAD/KCNA only | Original **CKA, CKAD, CKS, KCNA, and KCSA** banks including PSA, audit policies, Falco, Trivy, seccomp/AppArmor labs. |
| **Updates** | Manual git pull & rebuild | **Direct OTA updates** with auto-popup changelog modal, bank hot-reload, `./kf update`, optional `ota-watch.sh`, and WASM SW updates. |
| **Docs proxy** | Suffix allowlist only (leaks `discuss.kubernetes.io`) | **Allow + deny-override rules** (subdomain & path prefix blocks) via `kf-proxy`. |
| **Go dependencies** | Heavy dependency trees | **Zero external Go dependencies** — compiles offline in ~1 second. |

## Quickstart

### One-command install & launch (macOS / Linux / Windows)

Everything in **one command** — detects your OS/RAM, offers to install your container runtime, downloads `kube-forge`, validates all 223 tasks, builds, launches `http://localhost:8090`, and opens your browser:

**macOS & Linux (interactive: OrbStack / Docker Desktop / Apple `container`):**
```bash
curl -fsSL https://raw.githubusercontent.com/WhoisMonesh/kube-forge/main/scripts/install.sh | bash -s -- --auto-up
```

**Windows (PowerShell — interactive: Docker Desktop / Rancher Desktop / Podman Desktop):**
```powershell
& ([scriptblock]::Create((irm https://raw.githubusercontent.com/WhoisMonesh/kube-forge/main/scripts/install.ps1))) -AutoUp
```

<details>
<summary>Alternative package managers (Homebrew / Scoop) &amp; flags</summary>

- **Homebrew ([`WhoisMonesh/homebrew-tap`](https://github.com/WhoisMonesh/homebrew-tap)) — macOS & Linux:**
  ```bash
  brew install WhoisMonesh/tap/kube-forge && kube-forge up
  ```
- **Scoop ([`WhoisMonesh/scoop-bucket`](https://github.com/WhoisMonesh/scoop-bucket)) — Windows:**
  ```powershell
  scoop bucket add whoismonesh https://github.com/WhoisMonesh/scoop-bucket; scoop install kube-forge
  ```
- **Shell flags:** `--runtime=orbstack|docker|apple-container|skip`, `--auto-up`, `--ref=<tag>`, `--uninstall`, `--remove-runtime`
- **PowerShell flags:** `-Runtime docker|rancher|podman|skip`, `-AutoUp`, `-Ref <tag>`, `-Uninstall`, `-RemoveRuntime`
- **Version:** `main` is at `v0.5.0` ([`VERSION`](VERSION)); latest tagged GitHub release is [`v0.4.0`](https://github.com/WhoisMonesh/kube-forge/releases/tag/v0.4.0). **No Node.js or Go needed** — Docker builds both the React UI and Go binaries automatically.

</details>

### One-command cleanup / uninstall

Asks you interactively to choose:
- **`1) Remove kube-forge & keep runtime`** *(Recommended — keeps OrbStack / Docker / Apple `container`)*
- **`2) Remove EVERYTHING`** *(Also uninstalls OrbStack / Docker Desktop / Rancher / Podman / Apple `container`, plus taps/buckets & config dirs)*

**macOS & Linux:**
```bash
curl -fsSL https://raw.githubusercontent.com/WhoisMonesh/kube-forge/main/scripts/uninstall.sh | bash
```
*(Non-interactive flags: `-s -- --keep-runtime` · `-s -- --remove-runtime` · `-s -- --dry-run`)*

**Windows (PowerShell):**
```powershell
irm https://raw.githubusercontent.com/WhoisMonesh/kube-forge/main/scripts/uninstall.ps1 | iex
```
*(Non-interactive flags: `-KeepRuntime` · `-RemoveRuntime` · `-DryRun`)*

### 1. Validate banks, run tests & local dev server

```bash
./kf validate           # verifies all 5 banks (223 questions), weights, tips, docs[], 0 heredocs, 0 dupes
./kf test               # runs Go unit tests (incl. 3-phase verification for all 143 labs)
./kf dev                # auto-detects KUBECONFIG, rebuilds stale web/dist, picks free port (8095-8099)
./kf dev --test-ota     # previews the "New Version Available" OTA update modal locally
```

Or build the binaries directly:

```bash
./kf build
./bin/kf-server
```

Open http://localhost:8090.

### 2. Run with a real cluster (`k3s` / Apple `container` / `kind`)

```bash
./kf doctor
./kf up                 # lite profile (k3s + Gateway API + xterm.js + noVNC Firefox)
./kf up --profile apple # native Apple Silicon macOS 26+ `container` CLI (no Docker/OrbStack needed!)
./kf up --profile full  # full profile (kind multi-node + optional noVNC desktop)
./kf down
```

<details>
<summary>Corporate proxy, VPN &amp; custom root CA certificates</summary>

Pass your proxy settings or custom CA certificate when starting Docker-based profiles:

```bash
export HTTP_PROXY="http://proxy.corp:8080"
export HTTPS_PROXY="http://proxy.corp:8080"
export KF_EXTRA_CA_CERT="/path/to/corp-root-ca.crt"   # copied into gitignored deploy/certs/
./kf up
```

As a last resort for TLS-intercepting networks, `KF_CURL_INSECURE=1 ./kf up` disables curl TLS verification during image builds.

</details>

### 3. Direct OTA updates

Check and apply updates cleanly from either the browser **New Version Available** modal or the CLI:

```bash
./kf update --check                 # check origin for newer commits
./kf update                         # fast-forward pull + rebuild/reload active mode
./kf update --profile apple         # update native Apple container stack
./kf update --branch dev            # track nightly branch

# Optional background host watcher (no docker.sock mount needed)
bash scripts/ota-watch.sh --interval 120 --profile auto
```

### 4. Self-hosted CORS registry mirror (for Browser WASM)

The `dev` WASM nightly ships pre-wired to a free Cloudflare Worker CORS registry mirror (`mirror.gcr.io` → `public.ecr.aws/docker` → `registry-1.docker.io`). To deploy your own Worker or self-hosted `registry:3` + Caddy mirror, see [`deploy/wasm-registry-mirror/README.md`](deploy/wasm-registry-mirror/README.md).

### 5. Build the React + xterm.js UI

```bash
cd web && npm install && npm run build
```

## Repo layout

```text
kube-forge/
├── VERSION                     # Current version (0.5.0)
├── assets/
│   ├── banner.png              # Rendered README banner (1280×420)
│   └── banner.svg              # Editable SVG banner source
├── cmd/
│   ├── kf-server/              # HTTP API, session engine, parallel grader, WebSocket PTY, UI server
│   ├── kf-proxy/               # Allow + deny-override HTTP/HTTPS CONNECT documentation proxy
│   └── kf-opener/              # Internal Firefox ESR tab opener for noVNC desktop
├── internal/
│   ├── bank/                   # Bank loader, runtime/ vs private/ split, parameterized template renderer
│   ├── draw/                   # Keyed SHA-256 deterministic stratified + adaptive weak-domain sampler
│   ├── grader/                 # Parallel worker pool + declarative K8s/HTTP/security assertions + 3-phase lab tests
│   ├── session/                # State machine, mode gates, countdown clock, focus tracker, retry-seed tracking
│   ├── history/                # Durable attempt ledger (Training/Mastery/Exam), failedIds & JSON export/import
│   ├── updater/                # OTA update checker, changelog fetcher, self-rebuild & self-restart
│   ├── docsproxy/              # Allowlist + deny-override rule matcher + HTTP/CONNECT server
│   ├── terminal/               # Pure-Go RFC 6455 WebSocket + interactive PTY bridge (xterm.js + TIOCSWINSZ)
│   └── server/                 # HTTP routes, origin/CSRF guard, lab overview/reset, OTA & desktop proxy
├── banks/                      # 100% original question banks (cka-lite, ckad-lite, cks-lab, kcna-original, kcsa-original)
├── deploy/
│   ├── k3s/                    # Lite k3s compose profile + Gateway API manifest
│   ├── apple/                  # Native macOS 26+ Apple Silicon `container` stack scripts
│   ├── full/                   # Optional multi-node kind + noVNC compose profile
│   ├── desktop/                # XFCE4 + Xvnc + noVNC + Firefox ESR image & policies
│   ├── proxy/                  # kf-proxy container image
│   ├── server/                 # kf-server container image (17 CLI tools incl. kubectl, helm, yq, etcdutl, trivy)
│   ├── certs/                  # Optional gitignored corporate/VPN root CA certificates (.crt / .pem)
│   ├── cks/                    # CKS security configs (audit policy, Falco rules)
│   └── wasm-registry-mirror/   # Free Cloudflare Worker & Docker registry:3 + Caddy CORS mirror kit
├── scripts/
│   ├── install.sh / install.ps1       # One-command automated installers (macOS, Linux, Windows)
│   ├── uninstall.sh / uninstall.ps1   # Interactive cleanup/uninstall scripts
│   ├── ota-watch.sh                   # Optional host-side OTA auto-updater
│   └── validate_banks.py              # Strict validator (0 heredocs, 0 sed corruption, 0 duplicates)
├── web/                        # React + TypeScript + Vite + xterm.js SPA (incl. UpdateBanner modal)
└── kf                          # CLI launcher (doctor, validate, test, build, dev, up, update, down, status, logs, reset-state, uninstall)
```

## Contributing & Roadmap

- See [CONTRIBUTING.md](CONTRIBUTING.md) for adding original question banks and declarative `checks.json` assertions.
- See [docs/ROADMAP.md](docs/ROADMAP.md) for upcoming upgrades and community feature ideas.

## License & Trademarks

Licensed under the [Apache License 2.0](LICENSE).

All code and question banks in `kube-forge` are written from scratch as an independent open-source project. Not affiliated with CNCF, The Linux Foundation, or PSI. Kubernetes, CKA, CKAD, CKS, KCNA, and KCSA are trademarks of The Linux Foundation.
