#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/cka-q22-mem.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{.dep}}
  namespace: {{.namespace}}
  labels:
    app: {{.dep}}
spec:
  replicas: 1
  selector:
    matchLabels:
      app: {{.dep}}
  template:
    metadata:
      labels:
        app: {{.dep}}
    spec:
      containers:
        - name: app
          image: nginx:1.27-alpine
          ports:
            - containerPort: 80
          resources:
            requests:
              cpu: 15m
              memory: 16Mi
            limits:
              memory: 32Mi
EOF
kubectl apply -f /opt/course/cka-q22-mem.yaml
