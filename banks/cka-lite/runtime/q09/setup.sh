#!/usr/bin/env bash
set -euo pipefail
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: ResourceQuota
metadata:
  name: {{.quota}}
  namespace: {{.namespace}}
  labels:
    governance.kube-forge.io/type: compute
spec:
  hard:
    pods: "100"
    requests.cpu: "2"
    requests.memory: 2Gi
EOF
