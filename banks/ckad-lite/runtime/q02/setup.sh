#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create ns {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/ckad-q02-{{.routeName}}.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{.service}}
  namespace: {{.namespace}}
  labels:
    app.kubernetes.io/name: {{.service}}
spec:
  replicas: 1
  selector:
    matchLabels:
      app: {{.service}}
  template:
    metadata:
      labels:
        app: {{.service}}
    spec:
      containers:
        - name: web
          image: nginx:1.27-alpine
          ports:
            - containerPort: 80
          resources:
            requests: { cpu: "25m", memory: "32Mi" }
            limits: { memory: "128Mi" }
---
apiVersion: v1
kind: Service
metadata:
  name: {{.service}}
  namespace: {{.namespace}}
spec:
  selector:
    app: {{.service}}
  ports:
    - name: http
      port: 80
      targetPort: 80
---
apiVersion: gateway.networking.k8s.io/v1
kind: HTTPRoute
metadata:
  name: {{.routeName}}
  namespace: {{.namespace}}
  labels:
    app.kubernetes.io/name: {{.service}}
spec:
  parentRefs:
    - name: legacy-gw
      namespace: default
  rules:
    - matches:
        - path:
            type: PathPrefix
            value: /
      backendRefs:
        - name: {{.service}}
          port: 80
EOF
kubectl apply -f /opt/course/ckad-q02-{{.routeName}}.yaml
