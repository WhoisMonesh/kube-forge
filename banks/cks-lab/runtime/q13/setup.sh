#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/cks-q13-sec-quota.yaml
apiVersion: v1
kind: ResourceQuota
metadata:
  name: secrets-cap
  namespace: {{.namespace}}
spec:
  hard:
    secrets: "100"
EOF
kubectl apply -f /opt/course/cks-q13-sec-quota.yaml
