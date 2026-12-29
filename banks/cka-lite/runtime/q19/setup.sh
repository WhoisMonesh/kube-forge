#!/usr/bin/env bash
set -euo pipefail
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: Secret
metadata:
  name: db-creds
  namespace: {{.namespace}}
type: Opaque
stringData:
  TOKEN: "rotated-prod-token"
---
apiVersion: v1
kind: Pod
metadata:
  name: {{.pod}}
  namespace: {{.namespace}}
  labels:
    app: {{.pod}}
spec:
  containers:
    - name: worker
      image: busybox:1.37
      command: ["/bin/nonexistent_cmd", "-c", "sleep 3600"]
      env:
        - name: DB_TOKEN
          valueFrom:
            secretKeyRef:
              name: db-creds-stale
              key: TOKEN
      resources:
        requests:
          cpu: 10m
          memory: 16Mi
        limits:
          memory: 64Mi
EOF
