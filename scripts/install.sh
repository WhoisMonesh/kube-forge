#!/usr/bin/env bash
set -euo pipefail

# Wrap entire script in main() so bash parses the whole file before running,
# preventing child commands (brew, container, orbctl, colima) from eating stdin under `curl | bash`.
main() {
  REPO_URL="https://github.com/WhoisMonesh/kube-forge.git"
  INSTALL_DIR="${KUBE_FORGE_HOME:-$HOME/.kube-forge}"
  BIN_DIR="${KUBE_FORGE_BIN:-$HOME/.local/bin}"
  REF="${KUBE_FORGE_REF:-}"
  RUNTIME="${KUBE_FORGE_RUNTIME:-}"
  LAUNCH_MODE="${KUBE_FORGE_LAUNCH:-}"
  REGISTER_UPDATER="${KUBE_FORGE_REGISTER_UPDATER:-}"
  UNINSTALL=0
  REMOVE_RUNTIME=0

  for arg in "$@"; do
    case "$arg" in
      --uninstall) UNINSTALL=1 ;;
      --remove-runtime) REMOVE_RUNTIME=1 ;;
      --runtime=*) RUNTIME="${arg#--runtime=}" ;;
      --ref=*) REF="${arg#--ref=}" ;;
      --profile=*) LAUNCH_MODE="${arg#--profile=}" ;;
      --launch=*) LAUNCH_MODE="${arg#--launch=}" ;;
      --no-start) LAUNCH_MODE="none" ;;
      --register-updater=*) REGISTER_UPDATER="${arg#--register-updater=}" ;;
      --help|-h)
        cat <<'USAGE'
usage: install.sh [options]
  (Running with no flags shows interactive selection menus for every step.)

  --ref=<branch|tag>                                 Git branch or tag to install (prompts if omitted)
  --runtime=orbstack|colima|docker|podman|apple-container|skip
                                                     Container runtime to use/install (prompts if omitted)
  --profile=lite|apple|full|dev|none                 Start mode after install (prompts if omitted)
  --no-start                                         Alias for --profile=none
  --register-updater=yes|no                          Register kube-forge://update Terminal handler (prompts if omitted)
  --uninstall                                        Remove kube-forge cleanly
  --remove-runtime                                   With --uninstall, also remove OrbStack/Docker/Colima/Apple container
USAGE
        exit 0
        ;;
    esac
  done

  CYAN='\033[36m'
  GREEN='\033[32m'
  YELLOW='\033[33m'
  RED='\033[31m'
  BOLD='\033[1m'
  DIM='\033[2m'
  RESET='\033[0m'

  print_banner() {
    printf "%b" "${CYAN}"
    cat <<'ART'
  _          _                  __                      
 | | ___   _| |__   ___        / _| ___  _ __ __ _  ___ 
 | |/ / | | | '_ \ / _ \ _____| |_ / _ \| '__/ _` |/ _ \
 |   <| |_| | |_) |  __/_____|  _| (_) | | | (_| |  __/
 |_|\_\\__,_|_.__/ \___|      |_|  \___/|_|  \__, |\___|
                                             |___/      
ART
    printf "%b" "${RESET}"
    printf "  %bInteractive Installer%b  |  CKA · CKAD · CKS · KCNA · KCSA · CAPSTONE (248 tasks)\n" "${BOLD}" "${RESET}"
    printf "  %s\n\n" "https://github.com/WhoisMonesh/kube-forge"
  }

  step() { printf "%b==>%b %b%s%b\n" "${CYAN}" "${RESET}" "${BOLD}" "$1" "${RESET}"; }
  ok()   { printf "  %b✓%b %s\n" "${GREEN}" "${RESET}" "$1"; }
  warn() { printf "  %b!%b %s\n" "${YELLOW}" "${RESET}" "$1"; }
  fail() { printf "  %b✗%b %s\n" "${RED}" "${RESET}" "$1" >&2; exit 1; }

  # Safe interactive check (works both directly and under `curl ... | bash`).
  CAN_PROMPT=0
  if [ -r /dev/tty ] && (true </dev/tty) 2>/dev/null; then
    CAN_PROMPT=1
  fi

  prompt_tty() {
    local msg="$1"
    local reply=""
    printf "%b" "$msg" >/dev/tty
    IFS= read -r reply </dev/tty || reply=""
    printf "%s" "$reply"
  }

  wait_for_docker() {
    local tries="${1:-45}"
    for _ in $(seq 1 "$tries"); do
      if docker info >/dev/null 2>&1; then
        return 0
      fi
      sleep 2
    done
    return 1
  }

  ensure_brew() {
    if command -v brew >/dev/null 2>&1; then
      return 0
    fi
    step "Installing Homebrew..."
    NONINTERACTIVE=1 /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)" </dev/null
    for b in /opt/homebrew/bin /usr/local/bin; do
      [ -x "$b/brew" ] && export PATH="$b:$PATH"
    done
  }

  wire_homebrew_compose_plugin() {
    if docker compose version >/dev/null 2>&1; then
      return 0
    fi
    local plugin_dir=""
    for d in /opt/homebrew/lib/docker/cli-plugins /usr/local/lib/docker/cli-plugins; do
      if [ -d "$d" ]; then
        plugin_dir="$d"
        break
      fi
    done
    [ -n "$plugin_dir" ] || return 0
    local cfg="$HOME/.docker/config.json"
    mkdir -p "$HOME/.docker"
    if [ ! -f "$cfg" ]; then
      printf '{"cliPluginsExtraDirs":["%s"]}\n' "$plugin_dir" > "$cfg"
      ok "Configured Homebrew docker-compose plugin in ~/.docker/config.json"
    elif command -v python3 >/dev/null 2>&1; then
      python3 - "$cfg" "$plugin_dir" <<'PY' >/dev/null 2>&1 && ok "Added Homebrew docker-compose plugin to ~/.docker/config.json" || true
import json, sys
cfg, pdir = sys.argv[1], sys.argv[2]
data = json.load(open(cfg))
dirs = list(data.get("cliPluginsExtraDirs") or [])
if pdir not in dirs:
    dirs.append(pdir)
    data["cliPluginsExtraDirs"] = dirs
    json.dump(data, open(cfg, "w"), indent=2)
PY
    fi
  }

  runtime_status_badge() {
    local rt="$1"
    case "$rt" in
      orbstack)
        if command -v orbctl >/dev/null 2>&1; then
          orbctl status >/dev/null 2>&1 && printf "%b[installed · running]%b" "${GREEN}" "${RESET}" \
            || printf "%b[installed · stopped]%b" "${YELLOW}" "${RESET}"
        else
          printf "%b[not installed]%b" "${DIM}" "${RESET}"
        fi
        ;;
      colima)
        if command -v colima >/dev/null 2>&1; then
          colima status >/dev/null 2>&1 && printf "%b[installed · running]%b" "${GREEN}" "${RESET}" \
            || printf "%b[installed · stopped]%b" "${YELLOW}" "${RESET}"
        else
          printf "%b[not installed]%b" "${DIM}" "${RESET}"
        fi
        ;;
      docker)
        if [ "$(uname -s)" = "Darwin" ]; then
          if [ -d "/Applications/Docker.app" ]; then
            docker info >/dev/null 2>&1 && printf "%b[installed · running]%b" "${GREEN}" "${RESET}" \
              || printf "%b[installed · stopped]%b" "${YELLOW}" "${RESET}"
          else
            printf "%b[not installed]%b" "${DIM}" "${RESET}"
          fi
        else
          if command -v docker >/dev/null 2>&1; then
            docker info >/dev/null 2>&1 && printf "%b[installed · running]%b" "${GREEN}" "${RESET}" \
              || printf "%b[installed · stopped]%b" "${YELLOW}" "${RESET}"
          else
            printf "%b[not installed]%b" "${DIM}" "${RESET}"
          fi
        fi
        ;;
      podman)
        if command -v podman >/dev/null 2>&1; then
          printf "%b[installed]%b" "${GREEN}" "${RESET}"
        else
          printf "%b[not installed]%b" "${DIM}" "${RESET}"
        fi
        ;;
      apple-container)
        if command -v container >/dev/null 2>&1; then
          container system status >/dev/null 2>&1 && printf "%b[installed · running]%b" "${GREEN}" "${RESET}" \
            || printf "%b[installed · stopped]%b" "${YELLOW}" "${RESET}"
        else
          printf "%b[not installed]%b" "${DIM}" "${RESET}"
        fi
        ;;
    esac
  }

  install_or_start_runtime() {
    local os="$1"
    local arch="$2"
    local ram_gb="$3"
    local choice="$4"

    case "$choice" in
      orbstack)
        [ "$os" = "Darwin" ] || fail "OrbStack is macOS-only. Select docker or podman on Linux."
        if ! command -v orbctl >/dev/null 2>&1; then
          ensure_brew
          step "Installing OrbStack..."
          brew install --cask orbstack </dev/null
          export PATH="$HOME/.orbstack/bin:$PATH"
        fi
        step "Starting OrbStack..."
        orbctl start >/dev/null 2>&1 </dev/null || open -a OrbStack >/dev/null 2>&1 || true
        if wait_for_docker 45; then
          ok "OrbStack & Docker engine ready"
        else
          warn "OrbStack started. Finish first-run setup in the OrbStack window, then run 'kube-forge up'."
        fi
        ;;
      colima)
        [ "$os" = "Darwin" ] || fail "Colima selection is for macOS. Select docker or podman on Linux."
        if ! command -v colima >/dev/null 2>&1 || ! command -v docker >/dev/null 2>&1; then
          ensure_brew
          step "Installing Colima, Docker CLI & docker-compose..."
          brew install colima docker docker-compose </dev/null
        fi
        wire_homebrew_compose_plugin
        local cpus=4 mem=4
        if [ "${ram_gb:-8}" -le 8 ] 2>/dev/null; then
          cpus=2
          mem=4
        fi
        if ! colima status >/dev/null 2>&1; then
          step "Starting Colima VM (--cpu ${cpus} --memory ${mem})..."
          colima start --cpu "$cpus" --memory "$mem" </dev/null
        fi
        if wait_for_docker 30; then
          ok "Colima & Docker engine ready"
        else
          warn "Colima started, waiting on Docker socket. Run 'kube-forge doctor' to verify."
        fi
        ;;
      docker)
        if [ "$os" = "Darwin" ]; then
          if [ ! -d "/Applications/Docker.app" ]; then
            ensure_brew
            step "Installing Docker Desktop..."
            brew install --cask docker-desktop </dev/null || brew install --cask docker </dev/null
          fi
          step "Starting Docker Desktop..."
          warn "If Docker Desktop shows a first-run / EULA prompt, accept it in the window that opens."
          open -a Docker >/dev/null 2>&1 || true
          if wait_for_docker 60; then
            ok "Docker Desktop engine ready"
          else
            warn "Docker Desktop launched. Finish first-run setup, then run 'kube-forge up'."
          fi
        elif [ "$os" = "Linux" ]; then
          if ! command -v docker >/dev/null 2>&1; then
            step "Installing Docker Engine via get.docker.com..."
            curl -fsSL https://get.docker.com | sh </dev/null
          fi
          if ! docker info >/dev/null 2>&1 && command -v systemctl >/dev/null 2>&1; then
            sudo systemctl start docker >/dev/null 2>&1 || true
          fi
          if docker info >/dev/null 2>&1; then
            ok "Docker Engine ready"
          else
            warn "Docker Engine installed (you may need to log out/in or run: sudo usermod -aG docker \$USER)"
          fi
        else
          fail "Unsupported OS for --runtime=docker: $os"
        fi
        ;;
      podman)
        if [ "$os" = "Linux" ]; then
          if ! command -v podman >/dev/null 2>&1; then
            if command -v apt-get >/dev/null 2>&1; then
              step "Installing Podman via apt..."
              sudo apt-get update && sudo apt-get install -y podman </dev/null
            elif command -v dnf >/dev/null 2>&1; then
              step "Installing Podman via dnf..."
              sudo dnf install -y podman </dev/null
            else
              fail "Please install podman using your distro package manager."
            fi
          fi
          ok "Podman ready ($(podman --version 2>/dev/null || echo 'ok'))"
        else
          ensure_brew
          if ! command -v podman >/dev/null 2>&1; then
            step "Installing Podman..."
            brew install podman </dev/null
          fi
          ok "Podman ready ($(podman --version 2>/dev/null || echo 'ok'))"
        fi
        ;;
      apple-container)
        [ "$os" = "Darwin" ] || fail "Apple container is macOS 26+ (arm64) only."
        [ "$arch" = "arm64" ] || fail "Apple container requires Apple Silicon (arm64)."
        if ! command -v container >/dev/null 2>&1; then
          ensure_brew
          step "Installing Apple container CLI (macOS 26+ native)..."
          brew install container </dev/null
        fi
        step "Starting Apple container service & recommended kernel..."
        container system kernel set --recommended </dev/null >/dev/null 2>&1 || true
        container system start --disable-kernel-install </dev/null >/dev/null 2>&1 \
          || container system start </dev/null >/dev/null 2>&1 || true
        ok "Apple container ready ($(container --version 2>/dev/null || echo 'ok'))"
        ;;
      skip|"")
        warn "Skipping container runtime setup. Local Go/CLI mode and browser WASM mode work without containers."
        ;;
      *)
        fail "Unknown --runtime value: $choice (expected: orbstack, colima, docker, podman, apple-container, skip)"
        ;;
    esac
  }

  print_banner

  if [ "$UNINSTALL" -eq 1 ]; then
    if [ "$REMOVE_RUNTIME" -eq 1 ]; then
      exec bash "$INSTALL_DIR/scripts/uninstall.sh" --remove-runtime
    else
      exec bash "$INSTALL_DIR/scripts/uninstall.sh"
    fi
  fi

  # Ensure common paths are available immediately.
  for p in "$HOME/.orbstack/bin" "/opt/homebrew/bin" "/usr/local/bin" "$BIN_DIR"; do
    if [ -d "$p" ]; then
      case ":$PATH:" in
        *":$p:"*) ;;
        *) export PATH="$p:$PATH" ;;
      esac
    fi
  done

  OS="$(uname -s)"
  ARCH="$(uname -m)"
  RAM_GB="?"
  if [ "$OS" = "Darwin" ]; then
    BYTES=$(sysctl -n hw.memsize 2>/dev/null || echo 0)
    [ "$BYTES" -gt 0 ] && RAM_GB=$((BYTES / 1024 / 1024 / 1024))
  elif [ -r /proc/meminfo ]; then
    KB=$(awk '/MemTotal:/ {print $2}' /proc/meminfo)
    [ "${KB:-0}" -gt 0 ] && RAM_GB=$((KB / 1024 / 1024))
  fi

  step "Detected system: ${OS} (${ARCH}, ~${RAM_GB} GB RAM)"

  if ! command -v git >/dev/null 2>&1; then
    fail "git is required. Install it first (macOS: xcode-select --install | Linux: sudo apt install git)."
  fi
  ok "git found: $(git --version)"

  # 1) Channel / Branch selection (always shown interactively when --ref is omitted)
  if [ -z "$REF" ]; then
    if [ "$CAN_PROMPT" -eq 1 ]; then
      echo ""
      step "Step 1/4: Select kube-forge channel / branch"
      printf "    1) %bmain%b    — Stable (latest fixes & all 248 tasks) %b[default]%b\n" "${BOLD}" "${RESET}" "${GREEN}" "${RESET}"
      printf "    2) %bdev%b     — Nightly (WASM + experimental features)\n" "${BOLD}" "${RESET}"
      printf "    3) %bCustom%b  — Enter a specific branch or release tag (e.g. v0.7.1)\n" "${BOLD}" "${RESET}"
      pick_ref="$(prompt_tty "  Select [1-3] (default 1): ")"
      case "${pick_ref:-1}" in
        2) REF="dev" ;;
        3)
          custom_ref="$(prompt_tty "  Enter branch or tag (default main): ")"
          REF="${custom_ref:-main}"
          ;;
        *) REF="main" ;;
      esac
    else
      REF="main"
    fi
  fi
  ok "Channel/ref: ${REF}"

  # 2) Container runtime selection (always shown interactively when --runtime is omitted)
  if [ -z "$RUNTIME" ]; then
    if [ "$CAN_PROMPT" -eq 1 ]; then
      echo ""
      step "Step 2/4: Select container runtime"
      if [ "$OS" = "Darwin" ]; then
        printf "    1) OrbStack         %s — fastest & leanest on %s GB Mac\n" "$(runtime_status_badge orbstack)" "$RAM_GB"
        printf "    2) Colima           %s — open-source CLI VM + docker-compose\n" "$(runtime_status_badge colima)"
        printf "    3) Docker Desktop   %s — standard Docker GUI\n" "$(runtime_status_badge docker)"
        if [ "$ARCH" = "arm64" ]; then
          printf "    4) Apple container  %s — macOS 26+ native micro-VM + k8s\n" "$(runtime_status_badge apple-container)"
          printf "    5) Skip / Local Go  — no container runtime (CLI / local dev only)\n"
          pick_rt="$(prompt_tty "  Select [1-5]: ")"
          case "${pick_rt:-5}" in
            1) RUNTIME="orbstack" ;;
            2) RUNTIME="colima" ;;
            3) RUNTIME="docker" ;;
            4) RUNTIME="apple-container" ;;
            *) RUNTIME="skip" ;;
          esac
        else
          printf "    4) Skip / Local Go  — no container runtime (CLI / local dev only)\n"
          pick_rt="$(prompt_tty "  Select [1-4]: ")"
          case "${pick_rt:-4}" in
            1) RUNTIME="orbstack" ;;
            2) RUNTIME="colima" ;;
            3) RUNTIME="docker" ;;
            *) RUNTIME="skip" ;;
          esac
        fi
      elif [ "$OS" = "Linux" ]; then
        printf "    1) Docker Engine    %s — official Docker Engine (get.docker.com)\n" "$(runtime_status_badge docker)"
        printf "    2) Podman           %s — daemonless open-source alternative\n" "$(runtime_status_badge podman)"
        printf "    3) Skip / Local Go  — no container runtime (CLI / local dev only)\n"
        pick_rt="$(prompt_tty "  Select [1-3]: ")"
        case "${pick_rt:-3}" in
          1) RUNTIME="docker" ;;
          2) RUNTIME="podman" ;;
          *) RUNTIME="skip" ;;
        esac
      else
        RUNTIME="skip"
      fi
    else
      warn "Non-interactive shell: skipping runtime install (pass --runtime=orbstack|colima|docker|podman|apple-container|skip)."
      RUNTIME="skip"
    fi
  fi
  install_or_start_runtime "$OS" "$ARCH" "$RAM_GB" "$RUNTIME"

  # Clone or update kube-forge
  echo ""
  step "Installing kube-forge (${REF}) into ${INSTALL_DIR}"
  if [ -d "$INSTALL_DIR/.git" ]; then
    if ! git -C "$INSTALL_DIR" config --get-all remote.origin.fetch 2>/dev/null | grep -q 'refs/heads/\*'; then
      git -C "$INSTALL_DIR" config --add remote.origin.fetch "+refs/heads/*:refs/remotes/origin/*" 2>/dev/null || true
    fi
    git -C "$INSTALL_DIR" fetch --tags origin "+refs/heads/*:refs/remotes/origin/*" </dev/null
    if git -C "$INSTALL_DIR" show-ref --verify --quiet "refs/remotes/origin/${REF}"; then
      git -C "$INSTALL_DIR" checkout -q -B "$REF" "refs/remotes/origin/${REF}"
    else
      git -C "$INSTALL_DIR" checkout -q "$REF" 2>/dev/null || git -C "$INSTALL_DIR" checkout -q -B main "refs/remotes/origin/main"
    fi
    ok "Updated existing installation"
  else
    git clone --depth 1 --branch "$REF" "$REPO_URL" "$INSTALL_DIR" </dev/null 2>/dev/null \
      || git clone --depth 1 "$REPO_URL" "$INSTALL_DIR" </dev/null
    if ! git -C "$INSTALL_DIR" config --get-all remote.origin.fetch 2>/dev/null | grep -q 'refs/heads/\*'; then
      git -C "$INSTALL_DIR" config --add remote.origin.fetch "+refs/heads/*:refs/remotes/origin/*" 2>/dev/null || true
    fi
    ok "Cloned repository"
  fi

  chmod +x "$INSTALL_DIR/kf" "$INSTALL_DIR/scripts/uninstall.sh" "$INSTALL_DIR/scripts/register-protocol.sh" "$INSTALL_DIR/deploy/apple/"*.sh 2>/dev/null || true
  mkdir -p "$BIN_DIR"
  ln -sf "$INSTALL_DIR/kf" "$BIN_DIR/kube-forge"
  ok "Linked ${BIN_DIR}/kube-forge -> ${INSTALL_DIR}/kf"

  # 3) One-click updater URL handler option
  if [ -z "$REGISTER_UPDATER" ]; then
    if [ "$CAN_PROMPT" -eq 1 ]; then
      echo ""
      step "Step 3/4: One-click browser updater (kube-forge://update)"
      pick_upd="$(prompt_tty "  Register default Terminal handler for one-click updates? [Y/n]: ")"
      case "${pick_upd:-y}" in
        n|N|no|NO) REGISTER_UPDATER="no" ;;
        *) REGISTER_UPDATER="yes" ;;
      esac
    else
      REGISTER_UPDATER="yes"
    fi
  fi
  if [ "$REGISTER_UPDATER" = "yes" ]; then
    if [ -f "$INSTALL_DIR/scripts/register-protocol.sh" ]; then
      bash "$INSTALL_DIR/scripts/register-protocol.sh" || warn "Skipped one-click updater registration (run 'kube-forge setup-updater' later)"
    else
      warn "Selected ref '${REF}' predates one-click updater (choose 'main' or run 'kube-forge update')"
    fi
  else
    warn "Skipped kube-forge://update registration (run 'kube-forge setup-updater' anytime)"
  fi

  # Persist PATH in shell profile if ~/.local/bin isn't already configured.
  PROFILE_FILE=""
  if [ "$OS" = "Darwin" ] || [ "$(basename "${SHELL:-}")" = "zsh" ]; then
    PROFILE_FILE="$HOME/.zprofile"
  else
    PROFILE_FILE="$HOME/.bashrc"
  fi
  EXPORT_LINE="export PATH=\"$BIN_DIR:\$PATH\""
  if ! grep -Fq "$BIN_DIR" "$PROFILE_FILE" 2>/dev/null; then
    {
      echo ""
      echo "# kube-forge CLI"
      echo "$EXPORT_LINE"
    } >> "$PROFILE_FILE"
    ok "Added ${BIN_DIR} to ${PROFILE_FILE}"
  fi

  if command -v python3 >/dev/null 2>&1; then
    step "Verifying question banks"
    "$BIN_DIR/kube-forge" validate
  fi

  # 4) Launch mode selection (always prompts interactively)
  if [ -z "$LAUNCH_MODE" ]; then
    if [ "$CAN_PROMPT" -eq 1 ]; then
      echo ""
      step "Step 4/4: Choose what to start now"
      printf "    1) %blite%b   — k3s + xterm.js + noVNC desktop (http://localhost:8090)\n" "${BOLD}" "${RESET}"
      if [ "$OS" = "Darwin" ] && [ "$ARCH" = "arm64" ]; then
        printf "    2) %bapple%b  — macOS native Apple container Kubernetes cluster\n" "${BOLD}" "${RESET}"
        printf "    3) %bfull%b   — kind multi-node Kubernetes cluster\n" "${BOLD}" "${RESET}"
        printf "    4) %bdev%b    — local Go/CLI mode (no containers needed)\n" "${BOLD}" "${RESET}"
        printf "    5) %bnone%b   — finish installation without starting\n" "${BOLD}" "${RESET}"
        pick_launch="$(prompt_tty "  Select [1-5] (default 5): ")"
        case "${pick_launch:-5}" in
          1) LAUNCH_MODE="lite" ;;
          2) LAUNCH_MODE="apple" ;;
          3) LAUNCH_MODE="full" ;;
          4) LAUNCH_MODE="dev" ;;
          *) LAUNCH_MODE="none" ;;
        esac
      else
        printf "    2) %bfull%b   — kind multi-node Kubernetes cluster\n" "${BOLD}" "${RESET}"
        printf "    3) %bdev%b    — local Go/CLI mode (no containers needed)\n" "${BOLD}" "${RESET}"
        printf "    4) %bnone%b   — finish installation without starting\n" "${BOLD}" "${RESET}"
        pick_launch="$(prompt_tty "  Select [1-4] (default 4): ")"
        case "${pick_launch:-4}" in
          1) LAUNCH_MODE="lite" ;;
          2) LAUNCH_MODE="full" ;;
          3) LAUNCH_MODE="dev" ;;
          *) LAUNCH_MODE="none" ;;
        esac
      fi
    else
      LAUNCH_MODE="none"
    fi
  fi

  case "$LAUNCH_MODE" in
    lite)
      step "Starting kube-forge (lite profile)..."
      "$BIN_DIR/kube-forge" up --profile lite
      if [ "$OS" = "Darwin" ]; then open "http://localhost:8090" >/dev/null 2>&1 || true
      elif command -v xdg-open >/dev/null 2>&1; then xdg-open "http://localhost:8090" >/dev/null 2>&1 || true; fi
      exit 0
      ;;
    apple)
      step "Starting kube-forge (apple native container profile)..."
      "$BIN_DIR/kube-forge" up --profile apple
      if [ "$OS" = "Darwin" ]; then open "http://localhost:8090" >/dev/null 2>&1 || true; fi
      exit 0
      ;;
    full)
      step "Starting kube-forge (full kind profile)..."
      "$BIN_DIR/kube-forge" up --profile full
      if [ "$OS" = "Darwin" ]; then open "http://localhost:8090" >/dev/null 2>&1 || true
      elif command -v xdg-open >/dev/null 2>&1; then xdg-open "http://localhost:8090" >/dev/null 2>&1 || true; fi
      exit 0
      ;;
    dev)
      step "Starting kube-forge (local dev mode)..."
      exec "$BIN_DIR/kube-forge" dev
      ;;
    none|"")
      ;;
    *)
      warn "Unknown launch mode '${LAUNCH_MODE}' — skipping launch."
      ;;
  esac

  printf "\n%bInstallation complete!%b\n\n" "${GREEN}${BOLD}" "${RESET}"
  printf "  Run anytime:\n"
  printf "    %bkube-forge doctor%b\n" "${CYAN}" "${RESET}"
  printf "    %bkube-forge up%b                   (lite: k3s + desktop)\n" "${CYAN}" "${RESET}"
  printf "    %bkube-forge up --profile apple%b   (macOS native container)\n" "${CYAN}" "${RESET}"
  printf "    %bkube-forge up --profile full%b    (kind multi-node)\n" "${CYAN}" "${RESET}"
  printf "    %bkube-forge dev%b                  (local Go, no containers)\n" "${CYAN}" "${RESET}"
  printf "    %bhttp://localhost:8090%b\n\n" "${BOLD}" "${RESET}"
  printf "  (Open a new terminal tab if 'kube-forge' isn't on PATH yet.)\n"
}

main "$@"
