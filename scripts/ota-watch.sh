#!/usr/bin/env bash
# Optional host-side OTA auto-updater for kube-forge (Docker / Apple container / local Go).
# Checks GitHub periodically and automatically upgrades + restarts without mounting docker.sock.
#
# Usage:
#   bash scripts/ota-watch.sh                 # check every 120s on current branch
#   bash scripts/ota-watch.sh --interval 60 --profile apple
set -euo pipefail

INTERVAL=120
BRANCH=""
PROFILE="auto"

while [ "$#" -gt 0 ]; do
  case "$1" in
    --interval) shift; INTERVAL="${1:-120}" ;;
    --interval=*) INTERVAL="${1#*=}" ;;
    --branch) shift; BRANCH="${1:-}" ;;
    --branch=*) BRANCH="${1#*=}" ;;
    --profile) shift; PROFILE="${1:-auto}" ;;
    --profile=*) PROFILE="${1#*=}" ;;
  esac
  shift || true
done

SCRIPT_DIR="$(cd -P "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd -P "$SCRIPT_DIR/.." && pwd)"
cd "$REPO_ROOT"

if [ -z "$BRANCH" ]; then
  BRANCH="$(git rev-parse --abbrev-ref HEAD 2>/dev/null || echo main)"
  [ "$BRANCH" = "HEAD" ] && BRANCH="main"
fi

echo "==> kube-forge OTA watcher active (branch=${BRANCH}, profile=${PROFILE}, interval=${INTERVAL}s)"
while true; do
  if ./kf update --check --branch "$BRANCH" >/dev/null 2>&1; then
    :
  else
    rc=$?
    if [ "$rc" -eq 10 ]; then
      echo "==> New version detected on origin/${BRANCH} — auto-upgrading..."
      ./kf update --branch "$BRANCH" --profile "$PROFILE" || echo "  ! Auto-upgrade failed; will retry next cycle"
    fi
  fi
  sleep "$INTERVAL"
done
