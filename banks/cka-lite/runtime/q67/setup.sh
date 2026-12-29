#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/cka-q67-deploy.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{.app}}
  namespace: {{.namespace}}
spec:
  replicas: 2
  selector:
    matchLabels:
      app: {{.app}}
  template:
    metadata:
      labels:
        app: {{.app}}
    spec:
      containers:
        - name: web
          image: nginx:1.27-alpine
          resources:
            requests:
              cpu: 10m
              memory: 16Mi
            limits:
              memory: 64Mi
EOF
kubectl apply -f /opt/course/cka-q67-deploy.yaml
kubectl rollout status deployment/{{.app}} -n {{.namespace}} --timeout=90s
kubectl set image deployment/{{.app}} web=nginx:does-not-exist-301 -n {{.namespace}}
