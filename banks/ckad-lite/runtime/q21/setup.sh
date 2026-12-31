#!/usr/bin/env bash
set -euo pipefail
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl apply -f - <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{.svc}}-web
  namespace: {{.namespace}}
spec:
  replicas: 1
  selector:
    matchLabels:
      app: {{.svc}}
      component: web
  template:
    metadata:
      labels:
        app: {{.svc}}
        component: web
    spec:
      containers:
        - name: web
          image: busybox:1.37
          command: ["sh", "-c", "mkdir -p /tmp/www; echo order service ok > /tmp/www/index.html; exec httpd -f -p 8080 -h /tmp/www"]
          ports:
            - containerPort: 8080
          readinessProbe:
            httpGet:
              path: /
              port: 8080
          resources:
            requests:
              cpu: 10m
              memory: 16Mi
            limits:
              memory: 64Mi
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{.svc}}-worker
  namespace: {{.namespace}}
spec:
  replicas: 1
  selector:
    matchLabels:
      app: {{.svc}}
      component: worker
  template:
    metadata:
      labels:
        app: {{.svc}}
        component: worker
    spec:
      containers:
        - name: worker
          image: busybox:1.37
          command: ["sh", "-c", "sleep 3600"]
          resources:
            requests:
              cpu: 10m
              memory: 16Mi
            limits:
              memory: 64Mi
---
apiVersion: v1
kind: Service
metadata:
  name: {{.svc}}
  namespace: {{.namespace}}
spec:
  selector:
    app: {{.svc}}
  ports:
    - name: http
      port: 80
      targetPort: 8080
---
apiVersion: v1
kind: Pod
metadata:
  name: client
  namespace: {{.namespace}}
spec:
  terminationGracePeriodSeconds: 2
  containers:
    - name: c
      image: busybox:1.37
      command: ["sh", "-c", "sleep 3600"]
      resources:
        requests:
          cpu: 10m
          memory: 16Mi
        limits:
          memory: 64Mi
EOF
