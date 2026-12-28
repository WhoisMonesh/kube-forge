#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/cka-q21-cfg.yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: {{.cm}}
  namespace: {{.namespace}}
  labels:
    app: cfg-app
data:
  APP_MODE: staging
  LOG_LEVEL: info
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: cfg-app
  namespace: {{.namespace}}
  labels:
    app: cfg-app
spec:
  replicas: 1
  selector:
    matchLabels:
      app: cfg-app
  template:
    metadata:
      labels:
        app: cfg-app
    spec:
      containers:
        - name: app
          image: nginx:1.27-alpine
          envFrom:
            - configMapRef:
                name: {{.cm}}
          resources:
            requests:
              cpu: 10m
              memory: 16Mi
            limits:
              memory: 64Mi
EOF
kubectl apply -f /opt/course/cka-q21-cfg.yaml
