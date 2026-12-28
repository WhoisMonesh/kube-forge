#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/cks-q42-nbs.yaml
apiVersion: v1
kind: Pod
metadata:
  name: {{.pod}}
  namespace: {{.namespace}}
spec:
  containers:
    - name: web
      image: busybox:1.37
      command: ["sh", "-c", "sleep 3600"]
      securityContext:
        capabilities:
          drop:
            - NET_RAW
          add:
            - SYS_ADMIN
      resources:
        requests:
          cpu: 10m
          memory: 16Mi
        limits:
          memory: 32Mi
EOF
kubectl apply -f /opt/course/cks-q42-nbs.yaml
