#!/usr/bin/env bash
set -euo pipefail

# Native Apple `container` CLI (macOS 26+ Apple Silicon) launcher for kube-forge.
# Uses `container cluster` for a real Kubernetes cluster + native `container` micro-VMs
# for kf-proxy, kf-desktop (XFCE4 + noVNC + Firefox ESR), and kf-server — NO Docker required!

SCRIPT_DIR="$(cd -P "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd -P "$SCRIPT_DIR/../.." && pwd)"
STATE_DIR="${KUBE_FORGE_APPLE_STATE:-$HOME/.kube-forge-apple}"
CLUSTER_NAME="kube-forge"
NET_NAME="kube-forge-net"

mkdir -p "$STATE_DIR/kube" "$STATE_DIR/course" "$STATE_DIR/backup" "$STATE_DIR/state"

if ! command -v container >/dev/null 2>&1; then
  echo "Error: Apple 'container' CLI not found. Install with: brew install container" >&2
  exit 1
fi

echo "==> Starting Apple container system service..."
if ! container system status >/dev/null 2>&1; then
  container system kernel set --recommended >/dev/null 2>&1 || true
  container system start </dev/null
fi

echo "==> Creating/ensuring Kubernetes cluster '${CLUSTER_NAME}' (native Apple Silicon VM)..."
if ! container cluster list 2>/dev/null | grep -qw "$CLUSTER_NAME"; then
  container cluster create --name "$CLUSTER_NAME" --cpus 2 --memory 2g
fi

echo "==> Exporting kubeconfig..."
KUBECONFIG_HOST="$STATE_DIR/kube/kubeconfig.yaml"
container cluster write-config --name "$CLUSTER_NAME" --kubeconfig "$KUBECONFIG_HOST"
export KUBECONFIG="$KUBECONFIG_HOST"

# Also copy kubeconfig for non-root candidate inside kf-desktop
cp "$KUBECONFIG_HOST" "$STATE_DIR/course/.kubeconfig"
chmod 600 "$STATE_DIR/course/.kubeconfig"

if command -v kubectl >/dev/null 2>&1; then
  echo "==> Checking Gateway API CRDs..."
  crd_count=$(kubectl get crd -o name 2>/dev/null | grep -c 'gateway.networking.k8s.io' || true)
  if [ "${crd_count:-0}" -lt 5 ]; then
    curl -4 -fsSL --connect-timeout 10 --retry 5 --retry-all-errors --retry-delay 2 \
      "https://github.com/kubernetes-sigs/gateway-api/releases/download/v1.2.1/standard-install.yaml" \
      | kubectl apply -f - >/dev/null 2>&1 || true
  fi
  kubectl apply -f "$REPO_ROOT/deploy/k3s/gateway-api.yaml" >/dev/null 2>&1 || true
fi

echo "==> Ensuring network '${NET_NAME}'..."
container network list 2>/dev/null | grep -qw "$NET_NAME" || container network create "$NET_NAME"

echo "==> Building kube-forge images natively via 'container build'..."
container build -f "$REPO_ROOT/deploy/proxy/Dockerfile" -t kube-forge-proxy:apple "$REPO_ROOT"
container build -f "$REPO_ROOT/deploy/desktop/Dockerfile" -t kube-forge-desktop:apple "$REPO_ROOT"
container build -f "$REPO_ROOT/deploy/server/Dockerfile" -t kube-forge-server:apple "$REPO_ROOT"

# Clean old containers before relaunching
for c in kube-forge-server kube-forge-desktop kube-forge-proxy; do
  container rm -f "$c" >/dev/null 2>&1 || true
done

echo "==> Starting kf-proxy (:3128)..."
container run -d --name kube-forge-proxy --network "$NET_NAME" \
  -e KF_PROXY_LISTEN="0.0.0.0:3128" \
  kube-forge-proxy:apple

PROXY_IP=$(container inspect kube-forge-proxy 2>/dev/null | python3 -c '
import json,sys
try:
    d=json.load(sys.stdin)
    item=d[0] if isinstance(d,list) else d
    nets=item.get("networks") or []
    addr=nets[0].get("address","") if nets else ""
    print(addr.split("/")[0])
except Exception:
    pass
' || true)
PROXY_ADDR="${PROXY_IP:-kube-forge-proxy}:3128"

echo "==> Starting kf-desktop (XFCE4 + noVNC + Firefox ESR)..."
container run -d --name kube-forge-desktop --network "$NET_NAME" \
  -v "$STATE_DIR/kube:/kube:ro" \
  -v "$STATE_DIR/course:/opt/course" \
  -v "$STATE_DIR/backup:/opt/backup" \
  kube-forge-desktop:apple

DESK_IP=$(container inspect kube-forge-desktop 2>/dev/null | python3 -c '
import json,sys
try:
    d=json.load(sys.stdin)
    item=d[0] if isinstance(d,list) else d
    nets=item.get("networks") or []
    addr=nets[0].get("address","") if nets else ""
    print(addr.split("/")[0])
except Exception:
    pass
' || true)
DESK_HOST="${DESK_IP:-kube-forge-desktop}"

echo "==> Starting kf-server (http://localhost:8090)..."
container run -d --name kube-forge-server --network "$NET_NAME" \
  -p 127.0.0.1:8090:8090 \
  -e KF_LISTEN="0.0.0.0:8090" \
  -e KF_PROFILE="apple+desktop" \
  -e KF_GRADE_WORKERS="4" \
  -e KF_BANKS_DIR="/app/banks" \
  -e KF_STATIC_DIR="/app/web/dist" \
  -e KF_STATE_DIR="/state" \
  -e KF_DESKTOP_ADDR="${DESK_HOST}:6080" \
  -e KF_OPENER_ADDR="${DESK_HOST}:6081" \
  -e KF_PROXY_ADDR="$PROXY_ADDR" \
  -e KUBECONFIG="/kube/kubeconfig.yaml" \
  -v "$REPO_ROOT/banks:/app/banks:ro" \
  -v "$REPO_ROOT/deploy/k3s/gateway-api.yaml:/etc/kube-forge/gateway-api.yaml:ro" \
  -v "$STATE_DIR/kube:/kube:ro" \
  -v "$STATE_DIR/course:/opt/course" \
  -v "$STATE_DIR/backup:/opt/backup" \
  -v "$STATE_DIR/state:/state" \
  kube-forge-server:apple

echo "==> Waiting for kube-forge API at http://localhost:8090 ..."
for _ in $(seq 1 45); do
  if curl -sf http://127.0.0.1:8090/api/ready >/dev/null 2>&1; then
    echo ""
    echo "kube-forge (Apple container) is READY at http://localhost:8090"
    exit 0
  fi
  sleep 2
done
echo "kube-forge (Apple container) started at http://localhost:8090 (check: container logs kube-forge-server)"
