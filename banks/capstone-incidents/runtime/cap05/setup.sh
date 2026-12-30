#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course/capstone/cap05
cat <<'KF_EOF_CAP05' > /opt/course/capstone/cap05/kube-apiserver.yaml
apiVersion: v1
kind: Pod
metadata:
  name: kube-apiserver
  namespace: kube-system
  labels:
    component: kube-apiserver
    node: {{.node}}
spec:
  hostNetwork: true
  containers:
    - name: kube-apiserver
      image: registry.k8s.io/kube-apiserver:v1.34.0
      command:
        - kube-apiserver
        - --etcd-servers=https://127.0.0.1:2399
        - --anonymous-auth=true
        - --authorization-mode=AlwaysAllow
        - --tls-cert-file=/etc/kubernetes/pki/apiserver.crt
KF_EOF_CAP05
cat <<'KF_EOF_CAP05' > /opt/course/capstone/cap05/pki-audit.json
{
  "node": "{{.node}}",
  "keyMode": "0644",
  "owner": "nobody:nogroup"
}
KF_EOF_CAP05
