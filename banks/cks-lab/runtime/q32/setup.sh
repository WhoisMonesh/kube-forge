#!/usr/bin/env bash
set -euo pipefail
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl apply -f - <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{.dep}}
  namespace: {{.namespace}}
spec:
  replicas: 1
  selector:
    matchLabels:
      app: {{.dep}}
  template:
    metadata:
      labels:
        app: {{.dep}}
    spec:
      containers:
        - name: app
          image: busybox:1.37
          command: ["sh", "-c", "sleep 3600"]
          securityContext:
            capabilities:
              drop:
                - MKNOD
          resources:
            requests:
              cpu: 10m
              memory: 16Mi
            limits:
              memory: 32Mi
EOF
