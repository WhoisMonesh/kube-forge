#!/usr/bin/env bash
set -euo pipefail
kubectl create ns {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: Secret
metadata:
  name: {{.secret}}
  namespace: {{.namespace}}
  labels:
    app.kubernetes.io/component: credentials
type: Opaque
stringData:
  APP_ENV: "production"
  LEGACY_TOKEN: "deprecated-rotate-me"
EOF
