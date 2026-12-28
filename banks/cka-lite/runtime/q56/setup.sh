#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/cka-q56-sts.yaml
apiVersion: v1
kind: Service
metadata:
  name: {{.sts}}-svc
  namespace: {{.namespace}}
spec:
  clusterIP: None
  selector:
    app: {{.sts}}
  ports:
    - name: data
      port: 80
---
apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: {{.sts}}
  namespace: {{.namespace}}
spec:
  serviceName: wrong-headless-svc
  replicas: 1
  selector:
    matchLabels:
      app: {{.sts}}
  template:
    metadata:
      labels:
        app: {{.sts}}
    spec:
      containers:
        - name: store
          image: nginx:1.27-alpine
          ports:
            - containerPort: 80
          resources:
            requests:
              cpu: 10m
              memory: 16Mi
            limits:
              memory: 64Mi
EOF
kubectl apply -f /opt/course/cka-q56-sts.yaml
