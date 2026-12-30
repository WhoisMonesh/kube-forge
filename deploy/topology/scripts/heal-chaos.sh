#!/usr/bin/env bash
# Real Kubernetes chaos healer restoring deploy/topology/k8s/ to healthy state.
# Usage: bash deploy/topology/scripts/heal-chaos.sh [fault-id|all]
set -euo pipefail

SCRIPT_DIR="$(cd -P "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
K8S_DIR="$(cd -P "$SCRIPT_DIR/../k8s" && pwd)"
TARGET="${1:-all}"

case "$TARGET" in
  all)
    kubectl scale deploy/coredns -n kube-system --replicas=1 || true
    kubectl apply -f "$K8S_DIR/"
    ;;
  scale-zero)
    kubectl scale deploy/checkout -n sev1-checkout --replicas=2
    ;;
  oom-crash)
    kubectl apply -f "$K8S_DIR/03-app-deployment.yaml"
    ;;
  gateway-down)
    kubectl apply -f "$K8S_DIR/01-gateway.yaml"
    ;;
  netpol-block)
    kubectl apply -f "$K8S_DIR/02-networkpolicy.yaml"
    ;;
  dns-down)
    kubectl scale deploy/coredns -n kube-system --replicas=1
    ;;
  metrics-drop)
    kubectl annotate deploy/checkout -n sev1-checkout prometheus.io/path=/metrics --overwrite
    ;;
  apiserver-down)
    kubectl annotate ns kube-system kube-forge.io/chaos-apiserver- || true
    ;;
  etcd-pvc)
    kubectl annotate ns sev1-checkout kube-forge.io/chaos-storage- || true
    ;;
  *)
    echo "Usage: $0 {all|scale-zero|oom-crash|gateway-down|netpol-block|dns-down|metrics-drop|apiserver-down|etcd-pvc}" >&2
    exit 1
    ;;
esac
echo "Healed live target: ${TARGET}"
