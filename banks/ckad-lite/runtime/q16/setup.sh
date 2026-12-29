#!/usr/bin/env bash
set -euo pipefail
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl apply -f - <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: api
  namespace: {{.namespace}}
spec:
  replicas: 1
  selector:
    matchLabels:
      app: api
  template:
    metadata:
      labels:
        app: api
    spec:
      containers:
        - name: web
          image: nginx:1.27-alpine
          ports:
            - containerPort: 8080
---
apiVersion: v1
kind: Service
metadata:
  name: api
  namespace: {{.namespace}}
spec:
  selector:
    app: api
  ports:
    - name: http
      port: 8080
      targetPort: 8080
---
apiVersion: v1
kind: Pod
metadata:
  name: web-client
  namespace: {{.namespace}}
  labels:
    role: {{.role}}
spec:
  containers:
    - name: c
      image: busybox:1.37
      command: ["sh", "-c", "sleep 3600"]
---
apiVersion: v1
kind: Pod
metadata:
  name: rogue-client
  namespace: {{.namespace}}
  labels:
    role: untrusted
spec:
  containers:
    - name: c
      image: busybox:1.37
      command: ["sh", "-c", "sleep 3600"]
---
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: {{.policy}}
  namespace: {{.namespace}}
spec:
  podSelector:
    matchLabels:
      app: api
  policyTypes: ["Ingress"]
  ingress:
    - from:
        - podSelector:
            matchLabels:
              role: untrusted
      ports:
        - protocol: TCP
          port: 8080
EOF
