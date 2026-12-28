#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/cks-q21-sa-sealed.yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: {{.sa}}
  namespace: {{.namespace}}
automountServiceAccountToken: true
EOF
kubectl apply -f /opt/course/cks-q21-sa-sealed.yaml
