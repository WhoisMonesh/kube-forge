#!/usr/bin/env bash
set -euo pipefail

if [ -f /kube/kubeconfig.yaml ]; then
  sed 's#https://127.0.0.1:6443#https://k3s:6443#g' /kube/kubeconfig.yaml > /tmp/kubeconfig.yaml
  export KUBECONFIG=/tmp/kubeconfig.yaml
fi

exec /usr/local/bin/kf-server
