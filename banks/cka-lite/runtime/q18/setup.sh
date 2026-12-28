#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/cka-q18-strategy.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{.dep}}
  namespace: {{.namespace}}
  labels:
    app: {{.dep}}
spec:
  replicas: 2
  selector:
    matchLabels:
      app: {{.dep}}
  strategy:
    type: Recreate
  template:
    metadata:
      labels:
        app: {{.dep}}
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
EOF
kubectl apply -f /opt/course/cka-q18-strategy.yaml
