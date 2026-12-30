#!/usr/bin/env bash
set -euo pipefail
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: ConfigMap
metadata:
  name: api-ports-cfg
  namespace: {{.namespace}}
data:
  default.conf: |
    server {
      listen 8080;
      location / { return 200 "public-api-ok\n"; }
    }
    server {
      listen 9090;
      location / { return 200 "admin-restricted\n"; }
    }
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: api
  namespace: {{.namespace}}
spec:
  replicas: 1
  selector:
    matchLabels:
      role: api
  template:
    metadata:
      labels:
        role: api
    spec:
      containers:
        - name: web
          image: nginx:1.27-alpine
          ports:
            - containerPort: 8080
              name: public
            - containerPort: 9090
              name: admin
          volumeMounts:
            - name: cfg
              mountPath: /etc/nginx/conf.d/default.conf
              subPath: default.conf
      volumes:
        - name: cfg
          configMap:
            name: api-ports-cfg
---
apiVersion: v1
kind: Service
metadata:
  name: api
  namespace: {{.namespace}}
spec:
  selector:
    role: api
  ports:
    - name: public
      port: 8080
      targetPort: 8080
    - name: admin
      port: 9090
      targetPort: 9090
---
apiVersion: v1
kind: Pod
metadata:
  name: frontend
  namespace: {{.namespace}}
  labels:
    role: frontend
spec:
  containers:
    - name: client
      image: busybox:1.37
      command: ["sh", "-c", "sleep 3600"]
---
apiVersion: v1
kind: Pod
metadata:
  name: db
  namespace: {{.namespace}}
  labels:
    role: db
spec:
  containers:
    - name: db
      image: busybox:1.37
      command: ["sh", "-c", "sleep 3600"]
---
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: default-deny-ingress
  namespace: {{.namespace}}
spec:
  podSelector: {}
  policyTypes: ["Ingress"]
---
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: allow-frontend
  namespace: {{.namespace}}
spec:
  podSelector:
    matchLabels:
      role: api
  policyTypes: ["Ingress"]
  ingress:
    - from:
        - podSelector:
            matchLabels:
              role: wrong-role
      ports:
        - protocol: TCP
          port: 9090
EOF
