#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl apply -f - <<'EOF'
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
            - containerPort: 80
              name: http
          resources:
            requests:
              cpu: 20m
              memory: 32Mi
            limits:
              memory: 64Mi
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
      targetPort: 80
EOF
cat <<'EOF' > /opt/course/cka-q02-httproute.yaml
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
kubectl apply -f /opt/course/cka-q02-httproute.yaml || true
