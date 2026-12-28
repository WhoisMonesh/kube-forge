#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/cka-q17-svc-selector.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: api-app
  namespace: {{.namespace}}
  labels:
    app: api-app
spec:
  replicas: 1
  selector:
    matchLabels:
      app: api-app
  template:
    metadata:
      labels:
        app: api-app
        tier: backend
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
  labels:
    app: api-app
spec:
  type: ClusterIP
  selector:
    app: api-typo
  ports:
    - name: http
      port: 80
      targetPort: 80
EOF
kubectl apply -f /opt/course/cka-q17-svc-selector.yaml
