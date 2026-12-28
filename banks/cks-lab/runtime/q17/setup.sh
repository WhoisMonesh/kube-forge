#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/cks-q17-dos-quota.yaml
apiVersion: v1
kind: ResourceQuota
metadata:
  name: sec-quota
  namespace: {{.namespace}}
spec:
  hard:
    pods: "200"
    requests.memory: 8Gi
EOF
kubectl apply -f /opt/course/cks-q17-dos-quota.yaml
