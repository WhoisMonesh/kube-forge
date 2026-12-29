#!/usr/bin/env bash
set -euo pipefail
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl create serviceaccount {{.sa}} -n {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl apply -f - <<'EOF'
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRoleBinding
metadata:
  name: {{.sa}}-admin-bind
subjects:
  - kind: ServiceAccount
    name: {{.sa}}
    namespace: {{.namespace}}
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: ClusterRole
  name: cluster-admin
EOF
