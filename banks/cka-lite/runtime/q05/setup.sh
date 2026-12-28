#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/cka-q05-netpol.yaml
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
kubectl apply -f /opt/course/cka-q05-netpol.yaml
