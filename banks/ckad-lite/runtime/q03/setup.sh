#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create ns {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/ckad-q03-{{.secret}}.yaml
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
kubectl apply -f /opt/course/ckad-q03-{{.secret}}.yaml
