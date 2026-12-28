#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
cat <<'EOF' > /opt/course/cka-q64-pv.yaml
apiVersion: v1
kind: PersistentVolume
metadata:
  name: {{.pv}}
  labels:
    storage.kube-forge.io/mode: static
spec:
  capacity:
    storage: 500Mi
  accessModes:
    - ReadWriteOnce
  persistentVolumeReclaimPolicy: Delete
  hostPath:
    path: /mnt/data/{{.pv}}
EOF
kubectl apply -f /opt/course/cka-q64-pv.yaml
