#!/usr/bin/env bash
set -euo pipefail
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: ConfigMap
metadata:
  name: {{.pod}}-nginx
  namespace: {{.namespace}}
data:
  default.conf: |
    server {
      listen 8080;
      location /healthz { return 200 "healthy\n"; }
      location / { return 200 "web-ok\n"; }
    }
---
apiVersion: v1
kind: Pod
metadata:
  name: {{.pod}}
  namespace: {{.namespace}}
  labels:
    app: {{.pod}}
    tier: frontend
spec:
  containers:
    - name: web
      image: nginx:does-not-exist-999
      imagePullPolicy: IfNotPresent
      ports:
        - containerPort: 8080
          name: http
      readinessProbe:
        httpGet:
          path: /healthz
          port: 80
        initialDelaySeconds: 2
        periodSeconds: 5
      resources:
        requests:
          cpu: 10m
          memory: 16Mi
        limits:
          memory: 64Mi
EOF
