#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course/capstone/cap09
cat <<'KF_EOF_CAP09' > /opt/course/capstone/cap09/role.yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: {{.sa}}-role
  namespace: {{.namespace}}
rules:
  - apiGroups: ["*"]
    resources: ["*"]
    verbs: ["*"]
KF_EOF_CAP09
cat <<'KF_EOF_CAP09' > /opt/course/capstone/cap09/sa.yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: {{.sa}}
  namespace: {{.namespace}}
automountServiceAccountToken: true
KF_EOF_CAP09
cat <<'KF_EOF_CAP09' > /opt/course/capstone/cap09/binding.yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: {{.sa}}-bind
  namespace: {{.namespace}}
subjects:
  - kind: ServiceAccount
    name: wrong-sa
    namespace: {{.namespace}}
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: {{.sa}}-role
KF_EOF_CAP09
