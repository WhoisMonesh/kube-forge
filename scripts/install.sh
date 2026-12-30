#!/usr/bin/env bash
set -euo pipefail

# Wrap entire script in main() so bash parses the whole file before running,
# preventing child commands (brew, container, orbctl) from eating stdin under `curl | bash`.
main() {
  REPO_URL="https://github.com/WhoisMonesh/kube-forge.git"
  INSTALL_DIR="${KUBE_FORGE_HOME:-$HOME/.kube-forge}"
  BIN_DIR="${KUBE_FORGE_BIN:-$HOME/.local/bin}"
  REF="${KUBE_FORGE_REF:-main}"
  AUTO_UP="${KUBE_FORGE_AUTO_UP:-0}"
  RUNTIME="${KUBE_FORGE_RUNTIME:-}"
  UNINSTALL=0
  REMOVE_RUNTIME=0

  for arg in "$@"; do
    case "$arg" in
      --auto-up) AUTO_UP=1 ;;
      --uninstall) UNINSTALL=1 ;;
      --remove-runtime) REMOVE_RUNTIME=1 ;;
      --runtime=*) RUNTIME="${arg#--runtime=}" ;;
      --ref=*) REF="${arg#--ref=}" ;;
      --help|-h)
        cat <<'USAGE'
usage: install.sh [options]
  --runtime=orbstack|docker|apple-container|skip   Container runtime to install if missing
  --auto-up                                         Start kube-forge immediately after install
  --ref=<branch|tag>                                Git branch or tag to install (default: main)
  --uninstall                                       Remove kube-forge cleanly
  --remove-runtime                                  With --uninstall, also remove OrbStack/Docker/Apple container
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
    printf "  %bAutomated Installer%b  |  CKA · CKAD · CKS · KCNA · KCSA · CAPSTONE (243 tasks)\n" "${BOLD}" "${RESET}"
    printf "  %s\n\n" "https://github.com/WhoisMonesh/kube-forge"
  }

  step() { printf "%b==>%b %b%s%b\n" "${CYAN}" "${RESET}" "${BOLD}" "$1" "${RESET}"; }
  ok()   { printf "  %b✓%b %s\n" "${GREEN}" "${RESET}" "$1"; }
  warn() { printf "  %b!%b %s\n" "${YELLOW}" "${RESET}" "$1"; }
  fail() { printf "  %b✗%b %s\n" "${RED}" "${RESET}" "$1" >&2; exit 1; }

  wait_for_docker() {
    local tries="${1:-45}"
    for _ in $(seq 1 "$tries"); do
      if [ -S /var/run/docker.sock ] || [ -S "$HOME/.docker/run/docker.sock" ] || [ -S "$HOME/.orbstack/run/docker.sock" ]; then
        docker info >/dev/null 2>&1 && return 0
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

  install_runtime_choice() {
    local os="$1"
    local arch="$2"
    local choice="$3"

    case "$choice" in
      orbstack)
        [ "$os" = "Darwin" ] || fail "OrbStack is macOS-only. Use --runtime=docker on Linux."
        ensure_brew
        step "Installing OrbStack (lightweight, best for 8 GB Macs)..."
        brew install --cask orbstack </dev/null
        export PATH="$HOME/.orbstack/bin:$PATH"
        step "Launching OrbStack..."
        orbctl start >/dev/null 2>&1 </dev/null || open -a OrbStack >/dev/null 2>&1 || true
        if wait_for_docker 45; then
          ok "OrbStack & Docker engine ready"
        else
          warn "OrbStack installed. Finish first-run setup in the OrbStack window, then run 'kube-forge up'."
        fi
        ;;
      docker)
        if [ "$os" = "Darwin" ]; then
          ensure_brew
          step "Installing Docker Desktop..."
          brew install --cask docker-desktop </dev/null || brew install --cask docker </dev/null
          step "Launching Docker Desktop..."
          warn "If Docker Desktop shows a first-run / EULA prompt, accept it in the window that opens."
          open -a Docker >/dev/null 2>&1 || true
          if wait_for_docker 60; then
            ok "Docker Desktop engine ready"
          else
            warn "Docker Desktop installed. Finish first-run setup in Docker Desktop, then run 'kube-forge up'."
          fi
        elif [ "$os" = "Linux" ]; then
          step "Installing Docker Engine via get.docker.com..."
          curl -fsSL https://get.docker.com | sh </dev/null
          ok "Docker Engine installed (you may need to log out/in or run: sudo usermod -aG docker \$USER)"
        else
          fail "Unsupported OS for --runtime=docker: $os"
        fi
        ;;
      apple-container)
        [ "$os" = "Darwin" ] || fail "Apple container is macOS 26+ (arm64) only."
        [ "$arch" = "arm64" ] || fail "Apple container requires Apple Silicon (arm64)."
        ensure_brew
        step "Installing Apple container CLI (macOS 26+ native)..."
        brew install container </dev/null
        step "Starting Apple container service & recommended kernel..."
        container system kernel set --recommended </dev/null >/dev/null 2>&1 || true
        container system start --disable-kernel-install </dev/null >/dev/null 2>&1 \
          || container system start </dev/null >/dev/null 2>&1 || true
        ok "Apple container ready ($(container --version 2>/dev/null || echo 'ok'))"
        ;;
      skip|"")
        warn "Skipping container runtime install. You can install OrbStack/Docker/Apple container later anytime."
        ;;
      *)
        fail "Unknown --runtime value: $choice (expected: orbstack, docker, apple-container, skip)"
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

  # Detect Docker / OrbStack / Apple container
  HAS_DOCKER=0
  HAS_APPLE=0
  if command -v docker >/dev/null 2>&1; then
    HAS_DOCKER=1
    if ! docker info >/dev/null 2>&1 && command -v orbctl >/dev/null 2>&1; then
      step "Starting OrbStack..."
      orbctl start >/dev/null 2>&1 </dev/null || true
      wait_for_docker 20 || true
    fi
  fi
  if command -v container >/dev/null 2>&1; then
    HAS_APPLE=1
    if ! container system status >/dev/null 2>&1; then
      container system kernel set --recommended </dev/null >/dev/null 2>&1 || true
      container system start </dev/null >/dev/null 2>&1 || true
    fi
  fi

  if [ "$HAS_DOCKER" -eq 1 ] && docker info >/dev/null 2>&1; then
    ok "Docker reachable: $(docker version --format '{{.Server.Version}}' 2>/dev/null || echo 'ok')"
  elif [ "$HAS_APPLE" -eq 1 ] && [ -z "$RUNTIME" ]; then
    ok "Apple container detected: $(container --version 2>/dev/null || echo 'ok')"
    if [ -r /dev/tty ]; then
      printf "  Keep Apple container? [Y] or switch to OrbStack/Docker [s]: "
      read -r sw </dev/tty || sw="y"
      case "${sw:-y}" in
        s|S|switch|SWITCH)
          echo ""
          printf "  %bChoose a container runtime to install:%b\n" "${BOLD}" "${RESET}"
          printf "    1) OrbStack         %b(Recommended — fastest & leanest on %s GB Mac)%b\n" "${GREEN}" "$RAM_GB" "${RESET}"
          printf "    2) Docker Desktop   (Standard Docker UI)\n"
          printf "    3) Apple container  (Keep current macOS 26+ native CLI)\n"
          printf "    4) Skip for now     (CLI + MCQ/local Go mode only)\n"
          printf "  Select [1-4] (default 1): "
          read -r pick </dev/tty || pick="3"
          case "${pick:-1}" in
            1) install_runtime_choice "$OS" "$ARCH" "orbstack" ;;
            2) install_runtime_choice "$OS" "$ARCH" "docker" ;;
            4) install_runtime_choice "$OS" "$ARCH" "skip" ;;
            *) ok "Keeping Apple container" ;;
          esac
          ;;
      esac
    fi
  elif [ -n "$RUNTIME" ]; then
    install_runtime_choice "$OS" "$ARCH" "$RUNTIME"
  elif [ "$HAS_DOCKER" -eq 1 ]; then
    warn "Docker CLI found, but daemon is not running yet. Start OrbStack or Docker Desktop before running 'kube-forge up'."
  else
    if [ -r /dev/tty ]; then
      echo ""
      if [ "$OS" = "Darwin" ]; then
        printf "  %bChoose a container runtime to install:%b\n" "${BOLD}" "${RESET}"
        printf "    1) OrbStack         %b(Recommended — fastest & leanest on %s GB Mac)%b\n" "${GREEN}" "$RAM_GB" "${RESET}"
        printf "    2) Docker Desktop   (Standard Docker UI)\n"
        if [ "$ARCH" = "arm64" ]; then
          printf "    3) Apple container  (macOS 26+ native micro-VM + Kubernetes cluster)\n"
        fi
        printf "    4) Skip for now     (CLI + MCQ/local Go mode only)\n"
        printf "  Select [1-4] (default 1): "
        read -r pick </dev/tty || pick="4"
        case "${pick:-1}" in
          1) install_runtime_choice "$OS" "$ARCH" "orbstack" ;;
          2) install_runtime_choice "$OS" "$ARCH" "docker" ;;
          3) install_runtime_choice "$OS" "$ARCH" "apple-container" ;;
          *) install_runtime_choice "$OS" "$ARCH" "skip" ;;
        esac
      elif [ "$OS" = "Linux" ]; then
        printf "  %bNo Docker engine detected.%b Install Docker Engine via get.docker.com? [Y/n]: " "${BOLD}" "${RESET}"
        read -r pick </dev/tty || pick="n"
        case "${pick:-y}" in
          y|Y|yes|YES) install_runtime_choice "$OS" "$ARCH" "docker" ;;
          *) install_runtime_choice "$OS" "$ARCH" "skip" ;;
        esac
      fi
    else
      warn "No container runtime detected (non-interactive shell)."
      warn "Re-run with --runtime=orbstack (macOS), --runtime=docker, or --runtime=apple-container."
    fi
  fi

  # Clone or update kube-forge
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
  if [ -f "$INSTALL_DIR/scripts/register-protocol.sh" ]; then
    bash "$INSTALL_DIR/scripts/register-protocol.sh" || warn "Skipped one-click updater registration (run 'kube-forge setup-updater' later)"
  else
    warn "Selected ref '${REF}' predates one-click updater (re-run without --ref or run 'kube-forge update')"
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

  if [ "$AUTO_UP" -eq 1 ]; then
    if (command -v docker >/dev/null 2>&1 && docker info >/dev/null 2>&1) || command -v container >/dev/null 2>&1; then
      step "Auto-starting kube-forge (--auto-up)"
      "$BIN_DIR/kube-forge" up
      if [ "$OS" = "Darwin" ]; then
        open "http://localhost:8090" >/dev/null 2>&1 || true
      elif command -v xdg-open >/dev/null 2>&1; then
        xdg-open "http://localhost:8090" >/dev/null 2>&1 || true
      fi
      exit 0
    else
      warn "Skipping --auto-up because no container runtime is ready yet."
    fi
  fi

  printf "\n%bInstallation complete!%b\n\n" "${GREEN}${BOLD}" "${RESET}"
  printf "  Run now:\n"
  printf "    %bkube-forge doctor%b\n" "${CYAN}" "${RESET}"
  printf "    %bkube-forge up%b\n" "${CYAN}" "${RESET}"
  printf "    %bhttp://localhost:8090%b\n\n" "${BOLD}" "${RESET}"
  printf "  (Open a new terminal tab if 'kube-forge' isn't on PATH yet.)\n"
}

main "$@"
