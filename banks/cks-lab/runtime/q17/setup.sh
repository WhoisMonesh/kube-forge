#!/usr/bin/env bash
set -euo pipefail
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: ResourceQuota
metadata:
  name: sec-quota
  namespace: {{.namespace}}
spec:
  hard:
    pods: "200"
    requests.memory: 8Gi
EOF
