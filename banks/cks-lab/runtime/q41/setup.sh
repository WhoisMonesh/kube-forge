#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/cks-q41-db-secret.yaml
apiVersion: v1
kind: Secret
metadata:
  name: {{.secret}}
  namespace: {{.namespace}}
type: Opaque
stringData:
  DB_PASSWORD: "s3cr3t-rotated-password"
---
apiVersion: v1
kind: Pod
metadata:
  name: {{.pod}}
  namespace: {{.namespace}}
spec:
  containers:
    - name: db-client
      image: busybox:1.37
      command: ["sh", "-c", "sleep 3600"]
      env:
        - name: DB_PASSWORD
          value: "HARDCODED_PLAINTEXT_SECRET"
      resources:
        requests:
          cpu: 10m
          memory: 16Mi
        limits:
          memory: 32Mi
EOF
kubectl apply -f /opt/course/cks-q41-db-secret.yaml
