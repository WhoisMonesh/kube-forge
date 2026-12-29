#!/usr/bin/env bash
set -euo pipefail
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: ConfigMap
metadata:
  name: {{.cm}}
  namespace: {{.namespace}}
data:
  APP_MODE: staging
  LOG_LEVEL: info
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: api-deploy
  namespace: {{.namespace}}
spec:
  replicas: 1
  selector:
    matchLabels:
      app: api-deploy
  template:
    metadata:
      labels:
        app: api-deploy
    spec:
      containers:
        - name: app
          image: nginx:1.27-alpine
          env:
            - name: APP_MODE
              valueFrom:
                configMapKeyRef:
                  name: {{.cm}}-stale
                  key: APP_MODE
          resources:
            requests:
              cpu: 10m
              memory: 16Mi
            limits:
              memory: 64Mi
EOF
