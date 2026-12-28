#!/usr/bin/env bash
set -euo pipefail

REPO_URL="https://github.com/WhoisMonesh/kube-forge.git"
INSTALL_DIR="${KUBE_FORGE_HOME:-$HOME/.kube-forge}"
BIN_DIR="${KUBE_FORGE_BIN:-$HOME/.local/bin}"
REF="${KUBE_FORGE_REF:-v0.3.1}"
AUTO_UP="${KUBE_FORGE_AUTO_UP:-0}"
UNINSTALL=0

for arg in "$@"; do
  case "$arg" in
    --auto-up) AUTO_UP=1 ;;
    --uninstall) UNINSTALL=1 ;;
    --ref=*) REF="${arg#--ref=}" ;;
    --help|-h)
      echo "usage: install.sh [--auto-up] [--ref=<tag>] [--uninstall]"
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
  printf "  %bAutomated Installer%b  |  CKA · CKAD · CKS · KCNA · KCSA (220 tasks)\n" "${BOLD}" "${RESET}"
  printf "  %s\n\n" "https://github.com/WhoisMonesh/kube-forge"
}

step() { printf "%b==>%b %b%s%b\n" "${CYAN}" "${RESET}" "${BOLD}" "$1" "${RESET}"; }
ok()   { printf "  %b✓%b %s\n" "${GREEN}" "${RESET}" "$1"; }
warn() { printf "  %b!%b %s\n" "${YELLOW}" "${RESET}" "$1"; }
fail() { printf "  %b✗%b %s\n" "${RED}" "${RESET}" "$1" >&2; exit 1; }

print_banner

if [ "$UNINSTALL" -eq 1 ]; then
  step "Uninstalling kube-forge"
  if [ -x "$INSTALL_DIR/kf" ]; then
    "$INSTALL_DIR/kf" uninstall || true
  fi
  rm -f "$BIN_DIR/kube-forge"
  rm -rf "$INSTALL_DIR"
  ok "Removed ${INSTALL_DIR} and ${BIN_DIR}/kube-forge"
  exit 0
fi

# Ensure common paths (OrbStack, Homebrew, ~/.local/bin) are available immediately.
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
step "Detected system: ${OS} (${ARCH})"

# Check git
if ! command -v git >/dev/null 2>&1; then
  fail "git is required. Install it first (macOS: xcode-select --install | Linux: sudo apt install git)."
fi
ok "git found: $(git --version)"

# Check Docker / OrbStack
if command -v docker >/dev/null 2>&1; then
  if ! docker info >/dev/null 2>&1 && command -v orbctl >/dev/null 2>&1; then
    step "Starting OrbStack..."
    orbctl start >/dev/null 2>&1 || true
    for _ in $(seq 1 20); do
      docker info >/dev/null 2>&1 && break
      sleep 1
    done
  fi
  if docker info >/dev/null 2>&1; then
    ok "Docker reachable: $(docker version --format '{{.Server.Version}}' 2>/dev/null || echo 'ok')"
  else
    warn "Docker CLI found, but daemon is not running yet. Start OrbStack or Docker Desktop before running 'kube-forge up'."
  fi
else
  warn "Docker / OrbStack not found."
  if [ "$OS" = "Darwin" ] && command -v brew >/dev/null 2>&1; then
    warn "Recommended on macOS: brew install --cask orbstack"
  elif [ "$OS" = "Linux" ]; then
    warn "Install Docker Engine: https://docs.docker.com/engine/install/"
  fi
fi

# Clone or update kube-forge
step "Installing kube-forge (${REF}) into ${INSTALL_DIR}"
if [ -d "$INSTALL_DIR/.git" ]; then
  git -C "$INSTALL_DIR" fetch --tags origin
  git -C "$INSTALL_DIR" checkout -q "$REF" 2>/dev/null || git -C "$INSTALL_DIR" checkout -q main
  ok "Updated existing installation"
else
  git clone --depth 1 --branch "$REF" "$REPO_URL" "$INSTALL_DIR" 2>/dev/null \
    || git clone --depth 1 "$REPO_URL" "$INSTALL_DIR"
  ok "Cloned repository"
fi

chmod +x "$INSTALL_DIR/kf"
mkdir -p "$BIN_DIR"
ln -sf "$INSTALL_DIR/kf" "$BIN_DIR/kube-forge"
ok "Linked ${BIN_DIR}/kube-forge -> ${INSTALL_DIR}/kf"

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

# Run bank validation if python3 is present
if command -v python3 >/dev/null 2>&1; then
  step "Verifying question banks"
  "$BIN_DIR/kube-forge" validate
fi

if [ "$AUTO_UP" -eq 1 ]; then
  step "Auto-starting kube-forge stack (--auto-up)"
  "$BIN_DIR/kube-forge" up
  if [ "$OS" = "Darwin" ]; then
    open "http://localhost:8090" >/dev/null 2>&1 || true
  fi
  exit 0
fi

printf "\n%bInstallation complete!%b\n\n" "${GREEN}${BOLD}" "${RESET}"
printf "  Run now:\n"
printf "    %bkube-forge doctor%b\n" "${CYAN}" "${RESET}"
printf "    %bkube-forge up%b\n" "${CYAN}" "${RESET}"
printf "    %bhttp://localhost:8090%b\n\n" "${BOLD}" "${RESET}"
printf "  (Open a new terminal tab if 'kube-forge' isn't on PATH yet.)\n"
