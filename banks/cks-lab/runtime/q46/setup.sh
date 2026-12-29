#!/usr/bin/env bash
set -euo pipefail
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: ServiceAccount
metadata:
  name: {{.sa}}
  namespace: {{.namespace}}
imagePullSecrets:
  - name: stale-regcred
EOF
