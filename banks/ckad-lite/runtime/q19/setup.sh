#!/usr/bin/env bash
set -euo pipefail
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl apply -f - <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{.deploy}}
  namespace: {{.namespace}}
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
      terminationGracePeriodSeconds: 2
      containers:
        - name: web
          image: busybox:1.37
          command: ["sh", "-c", "echo warming cache; sleep 40; mkdir -p /tmp/www; echo ok > /tmp/www{{.path}}; echo ready; exec httpd -f -p 8080 -h /tmp/www"]
          ports:
            - containerPort: 8080
          readinessProbe:
            httpGet:
              path: {{.path}}
              port: 8080
            periodSeconds: 5
          livenessProbe:
            httpGet:
              path: {{.path}}
              port: 8080
            periodSeconds: 5
            failureThreshold: 3
          resources:
            requests:
              cpu: 10m
              memory: 16Mi
            limits:
              memory: 64Mi
EOF
