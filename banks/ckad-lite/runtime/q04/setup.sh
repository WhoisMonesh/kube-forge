#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create ns {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/ckad-q04-{{.pod}}.yaml
apiVersion: v1
kind: Pod
metadata:
  name: {{.pod}}
  namespace: {{.namespace}}
  labels:
    app.kubernetes.io/name: {{.pod}}
    tier: web
spec:
  containers:
    - name: web
      image: nginx:1.27-alpine
      ports:
        - name: http
          containerPort: 80
      livenessProbe:
        httpGet:
          path: /wrong-health-endpoint
          port: 80
        initialDelaySeconds: 5
        periodSeconds: 10
      resources:
        requests: { cpu: "25m", memory: "32Mi" }
        limits: { memory: "128Mi" }
EOF
kubectl apply -f /opt/course/ckad-q04-{{.pod}}.yaml
