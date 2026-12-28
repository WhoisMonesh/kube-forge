#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/cks-q38-tmp.yaml
apiVersion: v1
kind: Pod
metadata:
  name: {{.pod}}
  namespace: {{.namespace}}
spec:
  containers:
    - name: app
      image: busybox:1.37
      command: ["sh", "-c", "sleep 3600"]
      securityContext:
        readOnlyRootFilesystem: false
      volumeMounts:
        - name: scratch
          mountPath: /opt/bad-tmp
      resources:
        requests:
          cpu: 10m
          memory: 16Mi
        limits:
          memory: 32Mi
  volumes:
    - name: scratch
      emptyDir:
        sizeLimit: 16Mi
EOF
kubectl apply -f /opt/course/cks-q38-tmp.yaml
