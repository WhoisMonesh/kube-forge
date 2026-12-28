#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/cka-q08-hpa.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{.deploy}}
  namespace: {{.namespace}}
  labels:
    app: {{.deploy}}
spec:
  replicas: 1
  selector:
    matchLabels:
      app: {{.deploy}}
  template:
    metadata:
      labels:
        app: {{.deploy}}
    spec:
      containers:
        - name: app
          image: nginx:1.27-alpine
          ports:
            - containerPort: 80
          resources:
            requests:
              cpu: 25m
              memory: 32Mi
            limits:
              memory: 64Mi
---
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: {{.deploy}}
  namespace: {{.namespace}}
  labels:
    app: {{.deploy}}
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: {{.deploy}}
  minReplicas: 1
  maxReplicas: 2
  metrics:
    - type: Resource
      resource:
        name: cpu
        target:
          type: Utilization
          averageUtilization: 95
EOF
kubectl apply -f /opt/course/cka-q08-hpa.yaml
