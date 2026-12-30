#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course/capstone/cap17
cat <<'KF_EOF_CAP17' > /opt/course/capstone/cap17/deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{.app}}
  namespace: {{.namespace}}
spec:
  replicas: 2
  template:
    spec:
      containers:
        - name: api
          image: nginx:1.27-alpine
          resources:
            limits:
              memory: 16Mi
KF_EOF_CAP17
cat <<'KF_EOF_CAP17' > /opt/course/capstone/cap17/quota.yaml
apiVersion: v1
kind: ResourceQuota
metadata:
  name: tenant-quota
  namespace: {{.namespace}}
spec:
  hard:
    pods: "1"
    limits.memory: 128Mi
KF_EOF_CAP17
