#!/usr/bin/env bash
set -euo pipefail
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: ConfigMap
metadata:
  name: {{.cm}}
  namespace: {{.namespace}}
immutable: false
data:
  AUTH_ISSUER: "https://idp.corp.internal"
  TOKEN_TTL: "300"
EOF
