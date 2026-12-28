#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/cka-q32-obj-quota.yaml
apiVersion: v1
kind: ResourceQuota
metadata:
  name: obj-quota
  namespace: {{.namespace}}
spec:
  hard:
    services: "50"
    secrets: "50"
EOF
kubectl apply -f /opt/course/cka-q32-obj-quota.yaml
