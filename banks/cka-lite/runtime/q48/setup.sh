#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/cka-q48-deny-all.yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: deny-all
  namespace: {{.namespace}}
spec:
  podSelector: {}
  policyTypes:
    - Ingress
EOF
kubectl apply -f /opt/course/cka-q48-deny-all.yaml
