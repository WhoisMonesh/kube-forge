#!/usr/bin/env bash
set -euo pipefail
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl apply -f - <<'EOF'
apiVersion: policy/v1
kind: PodDisruptionBudget
metadata:
  name: {{.pdb}}
  namespace: {{.namespace}}
  labels:
    app: web
spec:
  minAvailable: 0
  selector:
    matchLabels:
      app: web
EOF
