#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/cka-q69-app.yaml
apiVersion: v1
kind: Secret
metadata:
  name: ingest-token-v1
  namespace: {{.namespace}}
stringData:
  token: lab-v1
---
apiVersion: v1
kind: Secret
metadata:
  name: ingest-token-v2
  namespace: {{.namespace}}
stringData:
  token: lab-v2
---
apiVersion: v1
kind: Service
metadata:
  name: collector
  namespace: {{.namespace}}
spec:
  selector:
    app: collector
  ports:
    - port: 80
      targetPort: 80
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
apiVersion: apps/v1
kind: Deployment
metadata:
  name: collector
  namespace: {{.namespace}}
spec:
  replicas: 1
  selector:
    matchLabels:
      app: collector
  template:
    metadata:
      labels:
        app: collector
    spec:
      containers:
        - name: web
          image: nginx:1.27-alpine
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
  name: producer
  namespace: {{.namespace}}
spec:
  replicas: 1
  selector:
    matchLabels:
      app: producer
  template:
    metadata:
      labels:
        app: producer
    spec:
      containers:
        - name: web
          image: busybox:1.37
          resources:
            requests:
              cpu: 10m
              memory: 16Mi
            limits:
              memory: 64Mi
          command: ["sh", "-c", "sleep 3600"]
          env:
            - name: INGEST_TOKEN
              valueFrom:
                secretKeyRef:
                    name: ingest-token-v1
                    key: token
EOF
kubectl apply -f /opt/course/cka-q69-app.yaml
kubectl rollout status deployment/collector -n {{.namespace}} --timeout=90s
kubectl rollout status deployment/producer -n {{.namespace}} --timeout=90s
