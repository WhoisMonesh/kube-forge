#!/usr/bin/env bash
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: Namespace
metadata:
  name: {{.namespace}}
  labels:
    env: unassigned
    app.kubernetes.io/managed-by: kube-forge
EOF
