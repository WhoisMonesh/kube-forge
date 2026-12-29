#!/usr/bin/env bash
set -euo pipefail
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl apply -f - <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: cip-app
  namespace: {{.namespace}}
  labels:
    app: cip-app
spec:
  replicas: 1
  selector:
    matchLabels:
      app: cip-app
  template:
    metadata:
      labels:
        app: cip-app
    spec:
      containers:
        - name: web
          image: nginx:1.27-alpine
          ports:
            - containerPort: 80
          resources:
            requests:
              cpu: 10m
              memory: 16Mi
            limits:
              memory: 64Mi
---
apiVersion: v1
kind: Service
metadata:
  name: {{.svc}}
  namespace: {{.namespace}}
spec:
  type: NodePort
  selector:
    app: cip-wrong
  ports:
    - name: http
      port: {{.port}}
      targetPort: 80
EOF
