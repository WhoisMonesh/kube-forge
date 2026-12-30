#!/usr/bin/env bash
set -euo pipefail
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: ConfigMap
metadata:
  name: {{.pod}}-cfg
  namespace: {{.namespace}}
data:
  default.conf: |
    server {
      listen 8080;
      location {{.path}} { return 200 "live\n"; }
      location / { return 200 "ok\n"; }
    }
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
    - name: web
      image: nginx:1.27-alpine
      ports:
        - containerPort: 8080
      livenessProbe:
        httpGet:
          path: /wrong-health-endpoint
          port: 80
        initialDelaySeconds: 2
        periodSeconds: 5
      volumeMounts:
        - name: cfg
          mountPath: /etc/nginx/conf.d/default.conf
          subPath: default.conf
  volumes:
    - name: cfg
      configMap:
        name: {{.pod}}-cfg
EOF
