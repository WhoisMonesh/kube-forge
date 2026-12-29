#!/usr/bin/env bash
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: Namespace
metadata:
  name: {{.namespace}}
  labels:
    security.kube-forge.io/pci-scope: "true"
    pod-security.kubernetes.io/enforce: privileged
    pod-security.kubernetes.io/audit: baseline
    pod-security.kubernetes.io/warn: baseline
EOF
