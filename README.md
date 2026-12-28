<p align="center">
  <img src="assets/banner.png" alt="kube-forge — Kubernetes Certification Simulator" width="100%" />
</p>

<h1 align="center">kube-forge</h1>

<p align="center">
  An independent, greenfield Kubernetes certification simulator built for fast local execution (including 8 GB laptops), anti-memorization parameterized exams, true answer-key separation, and declarative parallel grading.
</p>

<p align="center">
  <a href="https://github.com/WhoisMonesh/kube-forge/actions/workflows/ci.yml"><img alt="CI" src="https://img.shields.io/github/actions/workflow/status/WhoisMonesh/kube-forge/ci.yml?branch=main&style=flat-square&label=CI" /></a>
  <a href="https://github.com/WhoisMonesh/kube-forge/releases/tag/v0.4.0"><img alt="Release" src="https://img.shields.io/github/v/release/WhoisMonesh/kube-forge?style=flat-square&label=release&color=2563eb" /></a>
  <img alt="Go stdlib" src="https://img.shields.io/badge/Go-zero%20external%20deps-00ADD8?style=flat-square&logo=go&logoColor=white" />
  <img alt="Questions" src="https://img.shields.io/badge/questions-220%20original-10b981?style=flat-square" />
  <img alt="Tracks" src="https://img.shields.io/badge/tracks-CKA%20%7C%20CKAD%20%7C%20CKS%20%7C%20KCNA%20%7C%20KCSA-3b82f6?style=flat-square" />
  <img alt="License" src="https://img.shields.io/badge/license-Apache--2.0-slate?style=flat-square" />
</p>

## Highlights

- **5 original exam banks (220 questions):** `cka-lite` (**66-task pool**, 16 drawn per 2h exam), `ckad-lite` (16), `cks-lab` (**58-task pool**, 16 drawn per 2h exam), `kcna-original` (40 MCQs), and `kcsa-original` (40 MCQs) — every bank has domain weights summing to 100% and a built-in exam cheat sheet (`tips.md`).
- **Native Apple `container` support (macOS 26+ Apple Silicon):** Runs the entire simulator — Kubernetes `v1.35.5` cluster, `kf-proxy`, `kf-desktop` (`XFCE4` + `noVNC` + `Firefox ESR`), and `kf-server` — natively via `./kf up --profile apple` with **zero Docker or OrbStack required**.
- **Full desktop & terminal UX:** Built-in `xterm.js` PTY terminal with resize support, live **`Cluster`** overview tab (non-system Pods, Services, Warning Events), and containerized **XFCE4 + Xvnc + noVNC + Firefox ESR** desktop locked behind `kf-proxy`.
- **Internal docs opener (`kf-opener`):** Every single hands-on question includes official `docs[]` links that open straight inside VNC Firefox — blocked domains (`discuss.kubernetes.io`, `slack.k8s.io`, `kubernetes.io/blog/*`, `stackoverflow.com`) are enforced by `kf-proxy`.
- **Seeded anti-memorization tasks:** Deterministic 6-hex-char seed rendering (`{{.namespace}}`, `{{.app}}`, `{{.replicas}}`, etc.) with replayable seeds and adaptive weak-domain boosting.
- **Clean per-session & per-task resets:** Automatic wipe of stale non-system namespaces on session start/reset/delete, plus Training-mode **`Reset Task`** (`POST /api/questions/{id}/reset`).
- **Exam fidelity:** Untimed **Training**, half-time **Mastery**, and full-length **Exam** modes with 5-minute warning, auto-submit/grade at `0:00`, flag-for-review, persistent bookmarks, local scratchpad notes, Command Palette (`Cmd/Ctrl+K`), keyboard shortcuts (`[`, `]`, `f`, `t`, `?`), parallel **`Check All`**, and Markdown report export (`.md`).
- **Live analytics & observability:** Readiness dashboard with inline SVG score trend chart, pass streak, weakest-domain recommendations, **Export / Import JSON** history, live **`kf-proxy` audit feed**, inline **Pod Logs** viewer, **Cluster Nodes** API, and search/namespace filters.

## What's different from traditional simulators

| Capability | Classic approach | `kube-forge` |
|---|---|---|
| **Runtime footprint** | DinD + 2–5 `kind` nodes + desktop (9–16 GB RAM) | **Lite-first:** `k3s` + browser `xterm.js` PTY + optional `noVNC` desktop (~1–3 GB RAM). Optional `full` profile (`kind`). |
| **Questions** | Static names & namespaces per question | **Seeded parameterized templates** (`{{.namespace}}`, `{{.app}}`, `{{.replicas}}`, `{{.port}}`, etc.) — deterministic from a 6-hex-char seed. |
| **Answer-key boundary** | Single `/banks` mount (solutions readable inside candidate shell) | **Split layout:** `runtime/` (`setup.sh` + public fixtures only) vs. `private/` (`solution.md`, `hints.md`, `checks.json`) — `private/` is never mounted in candidate containers. |
| **Grading engine** | Serial Bash scripts over SSH | **Parallel worker-pool grader** supporting **declarative typed assertions** (`checks.json`) with partial credit + Bash fallback. |
| **Ingress / Routing** | Retired `ingress-nginx` | **Gateway API** (`GatewayClass`, `Gateway`, `HTTPRoute`). |
| **Security tracks** | CKA/CKAD/KCNA only | Original **CKA, CKAD, CKS, KCNA, and KCSA** banks including PSA, audit policies, Falco, Trivy, seccomp/AppArmor labs. |
| **Docs proxy** | Suffix allowlist only (leaks `discuss.kubernetes.io`) | **Allow + deny-override rules** (subdomain & path prefix blocks) via `kf-proxy`. |
| **Go dependencies** | Heavy dependency trees | **Zero external Go dependencies** — compiles offline in ~1 second. |

## Quickstart

### One-command install & launch (macOS / Linux / Windows)

Everything in **one command** — detects your OS/RAM, offers to install your container runtime, downloads `kube-forge`, validates all 220 tasks, builds, launches `http://localhost:8090`, and opens your browser:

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
- **Releases:** [Release `v0.4.0`](https://github.com/WhoisMonesh/kube-forge/releases/tag/v0.4.0) · **No Node.js or Go needed** — Docker builds both the React UI and Go binaries automatically.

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
./kf validate           # verifies all 5 banks (220 questions), weights, tips, docs[]
./kf test               # runs Go unit tests
./kf dev                # starts backend API locally (works without Docker for MCQs/validation)
```

Or build the binaries directly:

```bash
./kf build
./bin/kf-server
```

Open http://localhost:8090.

### 2. Run with a real cluster (`k3s` + Desktop + Docs Proxy)

```bash
./kf doctor
./kf up                 # lite profile (k3s + Gateway API + xterm.js + noVNC Firefox)
./kf up --profile apple # native Apple Silicon macOS 26+ `container` CLI (no Docker/OrbStack needed!)
./kf up --profile full  # full profile (kind multi-node + optional noVNC desktop)
./kf down
```

### 3. Build the React + xterm.js UI

```bash
cd web && npm install && npm run build
```

## Repo layout

```text
kube-forge/
├── assets/
│   └── banner.png     # Repository README banner
├── cmd/
│   ├── kf-server/     # HTTP API, session engine, parallel grader, WebSocket PTY, UI server
│   ├── kf-proxy/      # Allow + deny-override HTTP/HTTPS CONNECT documentation proxy
│   └── kf-opener/     # Internal Firefox ESR tab opener for noVNC desktop
├── internal/
│   ├── bank/          # Bank loader, runtime/ vs private/ split, parameterized template renderer
│   ├── draw/          # Keyed SHA-256 deterministic stratified + adaptive weak-domain sampler
│   ├── grader/        # Parallel worker pool + declarative K8s/HTTP/security assertions + script adapter
│   ├── session/       # State machine, mode gates, countdown clock, focus tracker
│   ├── history/       # Durable attempt ledger + domain rollups + JSON export/import
│   ├── docsproxy/     # Allowlist + deny-override rule matcher + HTTP/CONNECT server
│   ├── terminal/      # Pure-Go RFC 6455 WebSocket + interactive PTY bridge (xterm.js + TIOCSWINSZ)
│   └── server/        # HTTP routes, origin/CSRF guard, lab overview/reset, desktop proxy
├── banks/             # 100% original question banks (cka-lite, ckad-lite, cks-lab, kcna-original, kcsa-original)
├── deploy/
│   ├── k3s/           # Lite k3s compose profile + Gateway API manifest
│   ├── desktop/       # XFCE4 + Xvnc + noVNC + Firefox ESR image & policies
│   ├── proxy/         # kf-proxy container image
│   ├── server/        # kf-server container image (17 CLI tools incl. kubectl, helm, yq, etcdutl, trivy)
│   ├── full/          # Optional multi-node kind + noVNC compose profile
│   └── cks/           # CKS security configs (audit policy, Falco rules)
├── web/               # React + TypeScript + Vite + xterm.js SPA
└── kf                 # CLI launcher (doctor, validate, test, build, dev, up, down, status, logs, reset-state, uninstall)
```

## Contributing & Roadmap

- See [CONTRIBUTING.md](CONTRIBUTING.md) for adding original question banks and declarative `checks.json` assertions.
- See [docs/ROADMAP.md](docs/ROADMAP.md) for upcoming upgrades and community feature ideas.

## License & Trademarks

Licensed under the [Apache License 2.0](LICENSE).

All code and question banks in `kube-forge` are written from scratch as an independent open-source project. Not affiliated with CNCF, The Linux Foundation, or PSI. Kubernetes, CKA, CKAD, CKS, KCNA, and KCSA are trademarks of The Linux Foundation.
