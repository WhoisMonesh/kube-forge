#!/usr/bin/env bash
set -euo pipefail
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: LimitRange
metadata:
  name: default-limits
  namespace: {{.namespace}}
spec:
  limits:
    - type: Container
      default:
        memory: 2Gi
        cpu: 500m
      defaultRequest:
        memory: 64Mi
        cpu: 50m
EOF
