#!/usr/bin/env bash
set -euo pipefail
kubectl create ns {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: ConfigMap
metadata:
  name: {{.configmap}}
  namespace: {{.namespace}}
  labels:
    app.kubernetes.io/name: checkout-api
    app.kubernetes.io/component: config
    env: staging
  annotations:
    change-ticket: "CHG-1041"
data:
  {{.envKey}}: "debug-legacy"
  SERVICE_NAME: "checkout-api"
  REGION: "us-east-1"
  RETRY_LIMIT: "3"
EOF
