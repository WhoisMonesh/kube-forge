#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create ns {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/ckad-q10-{{.sa}}.yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: {{.sa}}
  namespace: {{.namespace}}
  labels:
    app.kubernetes.io/component: identity
    security-review: pending
automountServiceAccountToken: true
EOF
kubectl apply -f /opt/course/ckad-q10-{{.sa}}.yaml
