#!/usr/bin/env bash
set -euo pipefail

CLUSTER_NAME="kube-forge"
NET_NAME="kube-forge-net"
REMOVE_CLUSTER="${1:-}"

if ! command -v container >/dev/null 2>&1; then
  exit 0
fi

for c in kube-forge-server kube-forge-desktop kube-forge-proxy; do
  container rm -f "$c" >/dev/null 2>&1 || true
done

if [ "$REMOVE_CLUSTER" = "--delete-cluster" ] || [ "$REMOVE_CLUSTER" = "-v" ]; then
  container cluster delete --name "$CLUSTER_NAME" >/dev/null 2>&1 || true
  container network rm "$NET_NAME" >/dev/null 2>&1 || true
  for img in kube-forge-server:apple kube-forge-desktop:apple kube-forge-proxy:apple; do
    container image rm "$img" >/dev/null 2>&1 || true
  done
  rm -rf "${KUBE_FORGE_APPLE_STATE:-$HOME/.kube-forge-apple}"
fi
