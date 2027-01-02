#!/usr/bin/env bash
set -euo pipefail

main() {
  INSTALL_DIR="${KUBE_FORGE_HOME:-$HOME/.kube-forge}"
  BIN_DIR="${KUBE_FORGE_BIN:-$HOME/.local/bin}"
  DRY_RUN=0
  REMOVE_RUNTIME=0
  MODE_SET=0

  for arg in "$@"; do
    case "$arg" in
      --dry-run) DRY_RUN=1 ;;
      --remove-runtime) REMOVE_RUNTIME=1; MODE_SET=1 ;;
      --keep-runtime) REMOVE_RUNTIME=0; MODE_SET=1 ;;
      --help|-h)
        echo "usage: uninstall.sh [--dry-run] [--keep-runtime|--remove-runtime]"
        exit 0
        ;;
    esac
  done

  for p in "$HOME/.orbstack/bin" "/opt/homebrew/bin" "/usr/local/bin"; do
    if [ -d "$p" ]; then
      case ":$PATH:" in
        *":$p:"*) ;;
        *) export PATH="$p:$PATH" ;;
      esac
    fi
  done

  CYAN='\033[36m'
  GREEN='\033[32m'
  YELLOW='\033[33m'
  BOLD='\033[1m'
  RESET='\033[0m'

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
  printf "  %bComplete Cleanup / Uninstaller%b  |  macOS & Linux\n\n" "${BOLD}" "${RESET}"

  run() {
    if [ "$DRY_RUN" -eq 1 ]; then
      printf "  %b[dry-run]%b %s\n" "${YELLOW}" "${RESET}" "$*"
    else
      "$@"
    fi
  }

  step() { printf "%b==>%b %b%s%b\n" "${CYAN}" "${RESET}" "${BOLD}" "$1" "${RESET}"; }
  ok()   { printf "  %b✓%b %s\n" "${GREEN}" "${RESET}" "$1"; }

  # Ask interactively when neither --keep-runtime nor --remove-runtime was passed
  if [ "$DRY_RUN" -eq 0 ] && [ "$MODE_SET" -eq 0 ] && [ -r /dev/tty ]; then
    printf "  %bChoose cleanup mode:%b\n" "${BOLD}" "${RESET}"
    printf "    1) Remove kube-forge & keep runtime   %b(Recommended — keeps OrbStack / Docker / Apple container)%b\n" "${GREEN}" "${RESET}"
    printf "    2) Remove EVERYTHING                  (Also uninstalls OrbStack / Docker Desktop / Apple container)\n"
    printf "  Select [1-2] (default 1): "
    read -r pick </dev/tty || pick="1"
    case "${pick:-1}" in
      2) REMOVE_RUNTIME=1 ;;
      *) REMOVE_RUNTIME=0 ;;
    esac
    echo ""
  fi

  # 1. Remove kube-forge Docker containers, volumes, networks, and images
  COMPOSE_CMD=""
  if command -v docker >/dev/null 2>&1 && docker info >/dev/null 2>&1; then
    if docker compose version >/dev/null 2>&1; then
      COMPOSE_CMD="docker compose"
    elif command -v docker-compose >/dev/null 2>&1; then
      COMPOSE_CMD="docker-compose"
    fi
    step "Removing kube-forge Docker containers, volumes, network, and images"
    for cfg in \
      "$INSTALL_DIR/deploy/k3s/compose.yaml" \
      "$INSTALL_DIR/deploy/full/compose.yaml" \
      "$INSTALL_DIR/deploy/topology/docker-compose.yml"; do
      if [ -f "$cfg" ] && [ -n "$COMPOSE_CMD" ]; then
        run $COMPOSE_CMD -f "$cfg" down -v --remove-orphans || true
      fi
    done

    kf_containers=$(docker ps -aq --filter "name=^kube-forge-" || true)
    if [ -n "$kf_containers" ]; then
      run sh -c "docker rm -f $kf_containers" || true
    fi
    kf_volumes=$(docker volume ls -q --filter "name=^kube-forge_" || true)
    if [ -n "$kf_volumes" ]; then
      run sh -c "docker volume rm -f $kf_volumes" || true
    fi
    kf_nets=$(docker network ls -q --filter "name=^kube-forge_" || true)
    if [ -n "$kf_nets" ]; then
      run sh -c "docker network rm $kf_nets" || true
    fi
    for img in kube-forge-kf-server kube-forge-kf-proxy kube-forge-kf-desktop; do
      if docker image inspect "$img" >/dev/null 2>&1; then
        run docker rmi "$img" || true
      fi
    done
    ok "Docker resources cleaned"
  else
    printf "  %b!%b Docker not running — skipped container/volume cleanup.\n" "${YELLOW}" "${RESET}"
  fi

  # 1b. Remove Apple `container` resources if present
  if command -v container >/dev/null 2>&1; then
    step "Removing Apple container kube-forge resources"
    for c in kube-forge-server kube-forge-desktop kube-forge-proxy; do
      run container rm -f "$c" >/dev/null 2>&1 || true
    done
    if container cluster list 2>/dev/null | grep -qw "kube-forge"; then
      run container cluster delete --name kube-forge || true
    fi
    if container network list 2>/dev/null | grep -qw "kube-forge-net"; then
      run container network rm kube-forge-net || true
    fi
    for img in kube-forge-server:apple kube-forge-desktop:apple kube-forge-proxy:apple; do
      run container image rm "$img" >/dev/null 2>&1 || true
    done
    if [ -d "${KUBE_FORGE_APPLE_STATE:-$HOME/.kube-forge-apple}" ]; then
      run rm -rf "${KUBE_FORGE_APPLE_STATE:-$HOME/.kube-forge-apple}"
    fi
    ok "Apple container resources cleaned"
  fi

  # 2. Remove Homebrew formula & tap if installed
  if command -v brew >/dev/null 2>&1; then
    if brew list --formula kube-forge >/dev/null 2>&1; then
      step "Uninstalling Homebrew package"
      run brew uninstall kube-forge </dev/null || true
      ok "Removed Homebrew kube-forge"
    fi
    if [ "$REMOVE_RUNTIME" -eq 1 ] && brew tap 2>/dev/null | grep -qx "whoismonesh/tap"; then
      run brew untap whoismonesh/tap </dev/null || true
    fi
  fi

  # 3. Remove CLI symlink, protocol handler, & install directory
  step "Removing local installation files"
  if [ -d "$HOME/Applications/kube-forge Updater.app" ]; then
    run rm -rf "$HOME/Applications/kube-forge Updater.app"
    ok "Removed macOS kube-forge://update handler"
  fi
  if [ -f "$HOME/.local/share/applications/kube-forge-updater.desktop" ]; then
    run rm -f "$HOME/.local/share/applications/kube-forge-updater.desktop"
    command -v update-desktop-database >/dev/null 2>&1 && run update-desktop-database "$HOME/.local/share/applications" >/dev/null 2>&1 || true
    ok "Removed Linux kube-forge://update desktop entry"
  fi
  if [ -f "$HOME/.local/share/kube-forge-open-updater.sh" ]; then
    run rm -f "$HOME/.local/share/kube-forge-open-updater.sh"
  fi
  if [ -e "$BIN_DIR/kube-forge" ] || [ -L "$BIN_DIR/kube-forge" ]; then
    run rm -f "$BIN_DIR/kube-forge"
    ok "Removed ${BIN_DIR}/kube-forge"
  fi
  if [ -d "$INSTALL_DIR" ]; then
    run rm -rf "$INSTALL_DIR"
    ok "Removed ${INSTALL_DIR}"
  fi

  # 4. Clean PATH entry added by install.sh
  for rc in "$HOME/.zprofile" "$HOME/.bashrc"; do
    if [ -f "$rc" ] && grep -Fq "# kube-forge CLI" "$rc"; then
      step "Cleaning PATH entry from ${rc}"
      if [ "$DRY_RUN" -eq 1 ]; then
        printf "  %b[dry-run]%b remove kube-forge PATH block from %s\n" "${YELLOW}" "${RESET}" "$rc"
      else
        python3 - "$rc" "$BIN_DIR" <<'PY' 2>/dev/null || true
import sys
from pathlib import Path
p, bindir = Path(sys.argv[1]), sys.argv[2]
lines = p.read_text().splitlines()
out, skip_next = [], False
for ln in lines:
    if ln.strip() == "# kube-forge CLI":
        skip_next = True
        continue
    if skip_next and bindir in ln and "PATH=" in ln:
        skip_next = False
        continue
    skip_next = False
    out.append(ln)
p.write_text("\n".join(out).rstrip() + "\n")
PY
        ok "Cleaned ${rc}"
      fi
    fi
  done

  # 5. Optional: remove OrbStack / Docker Desktop / Apple container (--remove-runtime)
  if [ "$REMOVE_RUNTIME" -eq 1 ]; then
    step "Removing container runtimes (--remove-runtime)"
    if command -v orbctl >/dev/null 2>&1; then
      run orbctl stop </dev/null || true
    fi
    if command -v brew >/dev/null 2>&1; then
      brew list --cask orbstack >/dev/null 2>&1 && run brew uninstall --cask orbstack </dev/null || true
      brew list --cask docker-desktop >/dev/null 2>&1 && run brew uninstall --cask docker-desktop </dev/null || true
      brew list --cask docker >/dev/null 2>&1 && run brew uninstall --cask docker </dev/null || true
      brew list --formula container >/dev/null 2>&1 && run brew uninstall container </dev/null || true
    fi
    [ -d "/Applications/OrbStack.app" ] && run rm -rf "/Applications/OrbStack.app" || true
    [ -d "/Applications/Docker.app" ] && run rm -rf "/Applications/Docker.app" || true
    [ -d "$HOME/.orbstack" ] && run rm -rf "$HOME/.orbstack" || true
    [ -d "$HOME/.docker" ] && run rm -rf "$HOME/.docker" || true
    ok "Container runtimes removed"
  fi

  if [ "$DRY_RUN" -eq 1 ]; then
    printf "\n%bDry run complete — nothing was deleted.%b\n" "${YELLOW}${BOLD}" "${RESET}"
  else
    printf "\n%bkube-forge has been completely removed from your system.%b\n" "${GREEN}${BOLD}" "${RESET}"
    if [ "$REMOVE_RUNTIME" -eq 0 ]; then
      printf "  (OrbStack / Docker Desktop were kept. Re-run with --remove-runtime to remove them too.)\n"
    fi
  fi
}

main "$@"
