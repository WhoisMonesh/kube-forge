#!/usr/bin/env bash
set -euo pipefail
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl apply -f - <<'EOF'
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: {{.policy}}
  namespace: {{.namespace}}
  labels:
    security.kube-forge.io/baseline: default-deny
spec:
  podSelector: {}
  policyTypes:
    - Egress
  egress:
    - {}
EOF
