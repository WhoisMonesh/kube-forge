#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/cka-q45-ext.yaml
apiVersion: v1
kind: Service
metadata:
  name: {{.svc}}
  namespace: {{.namespace}}
  labels:
    app: db-alias
spec:
  type: ExternalName
  externalName: legacy.invalid.example
EOF
kubectl apply -f /opt/course/cka-q45-ext.yaml
