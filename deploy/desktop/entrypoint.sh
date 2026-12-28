#!/usr/bin/env bash
set -euo pipefail

mkdir -p /opt/course /opt/backup
chown candidate:candidate /opt/course /opt/backup 2>/dev/null || true

# Wait up to 120s for k3s/cluster kubeconfig
for _ in $(seq 1 60); do
  if [ -s /kube/kubeconfig.yaml ]; then
    break
  fi
  sleep 2
done
if [ -s /kube/kubeconfig.yaml ]; then
  sed 's#https://127.0.0.1:6443#https://k3s:6443#g' /kube/kubeconfig.yaml > /opt/course/.kubeconfig
  chown candidate:candidate /opt/course/.kubeconfig 2>/dev/null || true
  chmod 600 /opt/course/.kubeconfig 2>/dev/null || true
fi
sed -i 's#KUBECONFIG=/kube/kubeconfig.yaml#KUBECONFIG=/opt/course/.kubeconfig#g' /home/candidate/.bashrc || true

su - candidate -c "Xvnc :1 -geometry 1600x900 -depth 24 -SecurityTypes None -localhost yes -AcceptCutText=1 -SendCutText=1 -MaxCutText 2097152" &
xvnc_pid=$!

until su - candidate -c 'DISPLAY=:1 xset q' >/dev/null 2>&1; do
  kill -0 "$xvnc_pid" 2>/dev/null || { echo "Xvnc failed to start" >&2; exit 1; }
  sleep 1
done

su - candidate -c 'DISPLAY=:1 dbus-launch startxfce4' &
websockify --heartbeat=30 --web /usr/share/novnc 6080 localhost:5901 &
kf-opener &

echo "kube-forge desktop ready on :6080, opener on :6081 (Firefox locked to kf-proxy:3128)"
wait -n
