#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
cat <<'EOF' > /opt/course/cks-q26-psa-bs.yaml
apiVersion: v1
kind: Namespace
metadata:
  name: {{.namespace}}
  labels:
    pod-security.kubernetes.io/enforce: privileged
    pod-security.kubernetes.io/audit: baseline
EOF
kubectl apply -f /opt/course/cks-q26-psa-bs.yaml
