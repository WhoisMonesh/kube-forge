#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course/capstone/cap13
cat <<'KF_EOF_CAP13' > /opt/course/capstone/cap13/storageclass.yaml
apiVersion: storage.k8s.io/v1
kind: StorageClass
metadata:
  name: {{.sc}}
provisioner: kubernetes.io/no-provisioner
reclaimPolicy: Delete
volumeBindingMode: Immediate
KF_EOF_CAP13
cat <<'KF_EOF_CAP13' > /opt/course/capstone/cap13/statefulset.yaml
apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: postgres
  namespace: {{.namespace}}
spec:
  serviceName: wrong-headless
  replicas: 1
  volumeClaimTemplates:
    - metadata:
        name: pgdata
      spec:
        accessModes: ["ReadOnlyMany"]
        storageClassName: old-hdd
KF_EOF_CAP13
