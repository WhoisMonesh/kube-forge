#!/usr/bin/env bash
set -euo pipefail
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: Namespace
metadata:
  name: {{.namespace}}
  labels:
    owner: unknown
  annotations:
    tier: sandbox
EOF
