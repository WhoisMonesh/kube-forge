#!/usr/bin/env bash
set -euo pipefail
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: ConfigMap
metadata:
  name: {{.service}}-nginx
  namespace: {{.namespace}}
data:
  default.conf: |
    server {
      listen 8080;
      location / { return 200 "orders-ok\n"; }
      location /healthz { return 200 "ok\n"; }
    }
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{.service}}
  namespace: {{.namespace}}
  labels:
    app: {{.service}}
    tier: backend
spec:
  replicas: 1
  selector:
    matchLabels:
      app: {{.service}}
  template:
    metadata:
      labels:
        app: {{.service}}
        tier: backend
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
          readinessProbe:
            httpGet:
              path: /healthz
              port: 8080
          resources:
            requests:
              cpu: 20m
              memory: 32Mi
            limits:
              memory: 64Mi
      volumes:
        - name: nginx-cfg
          configMap:
            name: {{.service}}-nginx
---
apiVersion: v1
kind: Service
metadata:
  name: {{.service}}
  namespace: {{.namespace}}
  labels:
    app: {{.service}}
spec:
  selector:
    app: {{.service}}
  ports:
    - name: http
      port: {{.port}}
      targetPort: 8080
---
apiVersion: gateway.networking.k8s.io/v1
kind: HTTPRoute
metadata:
  name: {{.routeName}}
  namespace: {{.namespace}}
  labels:
    app.kubernetes.io/part-of: edge-routing
    service: {{.service}}
spec:
  parentRefs:
    - name: legacy-gw
      namespace: {{.namespace}}
  rules:
    - matches:
        - path:
            type: PathPrefix
            value: /
      backendRefs:
        - name: wrong-backend
          port: 9999
EOF
