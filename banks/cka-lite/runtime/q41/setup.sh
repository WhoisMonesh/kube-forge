#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
cat <<'EOF' > /opt/course/cka-q41-ops-ns.yaml
apiVersion: v1
kind: Namespace
metadata:
  name: {{.namespace}}
  labels:
    owner: unknown
  annotations:
    tier: sandbox
EOF
kubectl apply -f /opt/course/cka-q41-ops-ns.yaml
