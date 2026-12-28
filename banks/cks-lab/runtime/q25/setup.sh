#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl create serviceaccount {{.sa}} -n {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/cks-q25-exec-rbac.yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: {{.sa}}-role
  namespace: {{.namespace}}
rules:
  - apiGroups: [""]
    resources: ["pods", "pods/exec"]
    verbs: ["get", "list", "create"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: {{.sa}}-binding
  namespace: {{.namespace}}
subjects:
  - kind: ServiceAccount
    name: {{.sa}}
    namespace: {{.namespace}}
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: {{.sa}}-role
EOF
kubectl apply -f /opt/course/cks-q25-exec-rbac.yaml
