#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/cks-q09-quarantine.yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: {{.policy}}
  namespace: {{.namespace}}
spec:
  podSelector: {}
  policyTypes:
    - Ingress
EOF
kubectl apply -f /opt/course/cks-q09-quarantine.yaml
