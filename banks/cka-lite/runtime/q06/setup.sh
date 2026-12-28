#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/cka-q06-pvc.yaml
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: {{.pvc}}
  namespace: {{.namespace}}
  labels:
    app.kubernetes.io/component: storage
spec:
  accessModes:
    - ReadWriteOnce
  resources:
    requests:
      storage: 256Mi
EOF
kubectl apply -f /opt/course/cka-q06-pvc.yaml
