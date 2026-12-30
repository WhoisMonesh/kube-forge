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
      location /healthz { return 200 "ok\n"; }
      location / { return 200 "service-ok\n"; }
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
          path: /wrong-healthz-endpoint
          port: 8080
        initialDelaySeconds: 2
        periodSeconds: 5
      readinessProbe:
        httpGet:
          path: /healthz
          port: 80
        initialDelaySeconds: 2
        periodSeconds: 5
      volumeMounts:
        - name: nginx-cfg
          mountPath: /etc/nginx/conf.d/default.conf
          subPath: default.conf
      resources:
        requests:
          cpu: 10m
          memory: 16Mi
        limits:
          memory: 64Mi
  volumes:
    - name: nginx-cfg
      configMap:
        name: {{.pod}}-nginx
EOF
