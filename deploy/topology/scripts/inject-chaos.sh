#!/usr/bin/env bash
# Real Kubernetes chaos injector for deploy/topology/k8s/ live clusters.
# Usage: bash deploy/topology/scripts/inject-chaos.sh <fault-id>
set -euo pipefail

FAULT="${1:-}"
case "$FAULT" in
  scale-zero)
    kubectl scale deploy/checkout -n sev1-checkout --replicas=0
    ;;
  oom-crash)
    kubectl set resources deploy/checkout -n sev1-checkout --limits=memory=16Mi --requests=memory=8Mi
    ;;
  gateway-down)
    kubectl patch httproute/checkout-route -n sev1-checkout --type=merge \
      -p '{"spec":{"parentRefs":[{"name":"missing-gw","namespace":"edge-ingress"}]}}'
    ;;
  netpol-block)
    kubectl patch netpol/allow-gateway-to-checkout -n sev1-checkout --type=merge \
      -p '{"spec":{"podSelector":{"matchLabels":{"app":"blocked-selector"}}}}'
    ;;
  dns-down)
    kubectl scale deploy/coredns -n kube-system --replicas=0
    ;;
  metrics-drop)
    kubectl annotate deploy/checkout -n sev1-checkout prometheus.io/path=/broken-metrics --overwrite
    ;;
  apiserver-down)
    kubectl annotate ns kube-system kube-forge.io/chaos-apiserver=degraded --overwrite
    ;;
  etcd-pvc)
    kubectl annotate ns sev1-checkout kube-forge.io/chaos-storage=pvc-pending --overwrite
    ;;
  *)
    echo "Usage: $0 {scale-zero|oom-crash|gateway-down|netpol-block|dns-down|metrics-drop|apiserver-down|etcd-pvc}" >&2
    exit 1
    ;;
esac
echo "Injected live fault: ${FAULT}"
