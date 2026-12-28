#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/cka-q35-sa.yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: {{.sa}}
  namespace: {{.namespace}}
  labels:
    security.kube-forge.io/hardened: "true"
automountServiceAccountToken: true
EOF
kubectl apply -f /opt/course/cka-q35-sa.yaml
