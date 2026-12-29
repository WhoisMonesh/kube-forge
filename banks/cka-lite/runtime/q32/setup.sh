#!/usr/bin/env bash
set -euo pipefail
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: ResourceQuota
metadata:
  name: obj-quota
  namespace: {{.namespace}}
spec:
  hard:
    services: "50"
    secrets: "50"
EOF
