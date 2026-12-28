#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
cat <<'EOF' > /opt/course/cks-q12-psa-migrate.yaml
apiVersion: v1
kind: Namespace
metadata:
  name: {{.namespace}}
  labels:
    pod-security.kubernetes.io/warn: baseline
    pod-security.kubernetes.io/audit: baseline
EOF
kubectl apply -f /opt/course/cks-q12-psa-migrate.yaml
