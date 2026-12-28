#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/cka-q01-rbac.yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: {{.sa}}
  namespace: {{.namespace}}
  labels:
    app.kubernetes.io/managed-by: kube-forge
    team: platform-ci
automountServiceAccountToken: false
---
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: {{.role}}
  namespace: {{.namespace}}
  labels:
    app.kubernetes.io/managed-by: kube-forge
    policy: ci-readonly
rules:
  - apiGroups: [""]
    resources: ["pods"]
    verbs: ["get", "list", "delete"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: {{.role}}-binding
  namespace: {{.namespace}}
  labels:
    app.kubernetes.io/managed-by: kube-forge
subjects:
  - kind: ServiceAccount
    name: {{.sa}}
    namespace: {{.namespace}}
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: {{.role}}
EOF
kubectl apply -f /opt/course/cka-q01-rbac.yaml
