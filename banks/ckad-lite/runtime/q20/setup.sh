#!/usr/bin/env bash
set -euo pipefail
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl label namespace {{.namespace}} pod-security.kubernetes.io/enforce=restricted --overwrite
kubectl apply -f - <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{.deploy}}
  namespace: {{.namespace}}
spec:
  replicas: 2
  selector:
    matchLabels:
      app: {{.deploy}}
  template:
    metadata:
      labels:
        app: {{.deploy}}
    spec:
      containers:
        - name: web
          image: busybox:1.37
          command: ["sh", "-c", "mkdir -p /tmp/www; echo ok > /tmp/www/index.html; exec httpd -f -p 8080 -h /tmp/www"]
          ports:
            - containerPort: 8080
          resources:
            requests:
              cpu: 10m
              memory: 16Mi
            limits:
              memory: 64Mi
EOF
