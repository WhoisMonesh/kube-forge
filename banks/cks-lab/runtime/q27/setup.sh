#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/cks-q27-imm-cm.yaml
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
kubectl apply -f /opt/course/cks-q27-imm-cm.yaml
