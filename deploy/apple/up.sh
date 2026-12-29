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

inspect_net_field() {
  local name="$1"
  local field="$2"
  container inspect "$name" 2>/dev/null | python3 -c "
import json, sys
try:
    d = json.load(sys.stdin)
    item = d[0] if isinstance(d, list) else d
    nets = (item.get('status') or {}).get('networks') or item.get('networks') or []
    val = nets[0].get('$field', '') if nets else ''
    print(val.split('/')[0])
except Exception:
    pass
" || true
}

echo "==> Starting Apple container system service & kernel..."
if ! container system status >/dev/null 2>&1; then
  container system start --disable-kernel-install </dev/null >/dev/null 2>&1 || container system start </dev/null
fi
if [ ! -d "$HOME/Library/Application Support/com.apple.container/kernels" ] \
   || [ -z "$(ls -A "$HOME/Library/Application Support/com.apple.container/kernels" 2>/dev/null || true)" ]; then
  echo "==> Installing recommended Apple container Linux kernel..."
  container system kernel set --recommended </dev/null
fi

echo "==> Creating/ensuring Kubernetes cluster '${CLUSTER_NAME}' (native Apple Silicon VM)..."
if ! container cluster list 2>/dev/null | grep -qw "$CLUSTER_NAME"; then
  container cluster create --name "$CLUSTER_NAME" --cpus 2 --memory 2g
fi

echo "==> Exporting kubeconfig..."
RAW_KC="$STATE_DIR/kube/kubeconfig-host.yaml"
KUBECONFIG_VM="$STATE_DIR/kube/kubeconfig.yaml"
container cluster write-config --name "$CLUSTER_NAME" --kubeconfig "$RAW_KC"
chmod 644 "$RAW_KC"

echo "==> Ensuring network '${NET_NAME}'..."
container network list 2>/dev/null | grep -qw "$NET_NAME" || container network create "$NET_NAME"

# Build only if images do not exist yet (pass --rebuild to force rebuild).
# Remove existing tag first to avoid Apple container 1.8.x descriptor mismatch on overwrite.
if [ "${1:-}" = "--rebuild" ] || ! container image list 2>/dev/null | grep -q "kube-forge-proxy:apple"; then
  echo "==> Building kube-forge-proxy:apple..."
  container rm -f kube-forge-proxy >/dev/null 2>&1 || true
  container image rm kube-forge-proxy:apple >/dev/null 2>&1 || true
  container build -f "$REPO_ROOT/deploy/proxy/Dockerfile" -t kube-forge-proxy:apple "$REPO_ROOT"
fi
if [ "${1:-}" = "--rebuild" ] || ! container image list 2>/dev/null | grep -q "kube-forge-desktop:apple"; then
  echo "==> Building kube-forge-desktop:apple..."
  container rm -f kube-forge-desktop >/dev/null 2>&1 || true
  container image rm kube-forge-desktop:apple >/dev/null 2>&1 || true
  container build -f "$REPO_ROOT/deploy/desktop/Dockerfile" -t kube-forge-desktop:apple "$REPO_ROOT"
fi
if [ "${1:-}" = "--rebuild" ] || ! container image list 2>/dev/null | grep -q "kube-forge-server:apple"; then
  echo "==> Building kube-forge-server:apple..."
  container rm -f kube-forge-server >/dev/null 2>&1 || true
  container image rm kube-forge-server:apple >/dev/null 2>&1 || true
  KF_COMMIT="$(git -C "$REPO_ROOT" rev-parse --short=7 HEAD 2>/dev/null || true)"
  KF_VERSION="$(tr -d '[:space:]' < "$REPO_ROOT/VERSION" 2>/dev/null || echo 0.5.0)"
  KF_BUILT_AT="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
  container build -f "$REPO_ROOT/deploy/server/Dockerfile" \
    --build-arg "KF_VERSION=${KF_VERSION}" \
    --build-arg "KF_COMMIT=${KF_COMMIT}" \
    --build-arg "KF_BUILT_AT=${KF_BUILT_AT}" \
    -t kube-forge-server:apple "$REPO_ROOT"
fi

# Clean old containers before relaunching
for c in kube-forge-server kube-forge-desktop kube-forge-proxy; do
  container rm -f "$c" >/dev/null 2>&1 || true
done

echo "==> Starting kf-proxy (:3128)..."
container run -d --name kube-forge-proxy --network "$NET_NAME" \
  -e KF_PROXY_LISTEN="0.0.0.0:3128" \
  kube-forge-proxy:apple

PROXY_IP=$(inspect_net_field kube-forge-proxy ipv4Address)
GW_IP=$(inspect_net_field kube-forge-proxy ipv4Gateway)
PROXY_ADDR="${PROXY_IP:-kube-forge-proxy}:3128"

# Rewrite kubeconfig loopback (127.0.0.1:<port>) to the Apple container network gateway IP
# so micro-VMs reach the host-published Kubernetes API securely.
python3 - "$RAW_KC" "$KUBECONFIG_VM" "${GW_IP:-192.168.65.1}" "$CLUSTER_NAME" <<'PY'
import re, sys
src, dst, gw, cname = sys.argv[1], sys.argv[2], sys.argv[3], sys.argv[4]
text = open(src).read()
text = re.sub(r"https://127\.0\.0\.1:(\d+)", rf"https://{gw}:\1", text)
text = re.sub(r"(\s+)certificate-authority-data:.*", r"\1insecure-skip-tls-verify: true", text)
if "current-context:" not in text:
    text = text.rstrip() + f"\ncurrent-context: {cname}\n"
open(dst, "w").write(text)
PY
chmod 644 "$KUBECONFIG_VM"
cp "$KUBECONFIG_VM" "$STATE_DIR/course/.kubeconfig"
chmod 644 "$STATE_DIR/course/.kubeconfig"

echo "==> Starting kf-desktop (XFCE4 + noVNC + Firefox ESR)..."
container run -d --name kube-forge-desktop --network "$NET_NAME" \
  -v "$STATE_DIR/kube:/kube:ro" \
  -v "$STATE_DIR/course:/opt/course" \
  -v "$STATE_DIR/backup:/opt/backup" \
  kube-forge-desktop:apple

DESK_IP=$(inspect_net_field kube-forge-desktop ipv4Address)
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

echo "==> Waiting for kube-forge API & Kubernetes cluster at http://localhost:8090 ..."
for _ in $(seq 1 45); do
  if curl -sf http://127.0.0.1:8090/api/ready 2>/dev/null | grep -q '"clusterReady":true'; then
    echo ""
    echo "kube-forge (Apple container) is READY at http://localhost:8090"
    echo "  proxy:   ${PROXY_ADDR}"
    echo "  desktop: ${DESK_HOST}:6080 (opener :6081)"
    echo "  k8s gw:  ${GW_IP:-192.168.65.1}"
    exit 0
  fi
  sleep 2
done
echo "kube-forge (Apple container) started at http://localhost:8090 (check: container logs kube-forge-server)"
