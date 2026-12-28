#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
cat <<'EOF' > /opt/course/cka-q34-ns.yaml
apiVersion: v1
kind: Namespace
metadata:
  name: {{.namespace}}
  labels:
    env: unassigned
    app.kubernetes.io/managed-by: kube-forge
EOF
kubectl apply -f /opt/course/cka-q34-ns.yaml
