#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
cat <<'EOF' > /opt/course/cks-q01-psa-ns.yaml
apiVersion: v1
kind: Namespace
metadata:
  name: {{.namespace}}
  labels:
    security.kube-forge.io/pci-scope: "true"
    pod-security.kubernetes.io/enforce: privileged
    pod-security.kubernetes.io/audit: baseline
    pod-security.kubernetes.io/warn: baseline
EOF
kubectl apply -f /opt/course/cks-q01-psa-ns.yaml
