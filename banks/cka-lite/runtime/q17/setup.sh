#!/usr/bin/env bash
set -euo pipefail
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: ConfigMap
metadata:
  name: api-nginx-cfg
  namespace: {{.namespace}}
data:
  default.conf: |
    server {
      listen 8080;
      location / { return 200 "api-ok\n"; }
    }
---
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
    spec:
      containers:
        - name: web
          image: nginx:1.27-alpine
          ports:
            - containerPort: 8080
              name: http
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
            name: api-nginx-cfg
---
apiVersion: v1
kind: Service
metadata:
  name: {{.svc}}
  namespace: {{.namespace}}
spec:
  selector:
    app: api-typo
  ports:
    - name: http
      port: 80
      targetPort: 80
EOF
