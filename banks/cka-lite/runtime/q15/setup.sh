#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/cka-q15-pod.yaml
apiVersion: v1
kind: Pod
metadata:
  name: {{.pod}}
  namespace: {{.namespace}}
  labels:
    app: {{.pod}}
    tier: frontend
spec:
  containers:
    - name: web
      image: nginx:does-not-exist-999
      imagePullPolicy: IfNotPresent
      command: ["sh", "-c", "sleep 3600"]
      ports:
        - containerPort: 80
      resources:
        requests:
          cpu: 10m
          memory: 16Mi
        limits:
          memory: 64Mi
EOF
kubectl apply -f /opt/course/cka-q15-pod.yaml
