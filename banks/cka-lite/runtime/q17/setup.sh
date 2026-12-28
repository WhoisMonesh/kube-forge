#!/usr/bin/env bash
set -euo pipefail
kubectl create ns {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' | kubectl apply -f -
apiVersion: apps/v1
kind: Deployment
metadata: { name: api-app, namespace: {{.namespace}} }
spec:
  replicas: 1
  selector: { matchLabels: { app: api-app } }
  template:
    metadata: { labels: { app: api-app } }
    spec:
      containers:
        - { name: web, image: busybox:1.37, command: ["sh", "-c", "sleep 3600"], ports: [{ containerPort: 8080 }] }
---
apiVersion: v1
kind: Service
metadata: { name: {{.svc}}, namespace: {{.namespace}} }
spec:
  selector: { app: wrong-label }
  ports: [{ port: 8080, targetPort: 8080 }]
EOF
