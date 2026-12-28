#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/cka-q59-sidecar.yaml
apiVersion: v1
kind: Pod
metadata:
  name: {{.pod}}
  namespace: {{.namespace}}
  labels:
    app: {{.pod}}
spec:
  containers:
    - name: app
      image: busybox:1.37
      command: ["sh", "-c", "while true; do date >> /var/log/app.log; sleep 5; done"]
      volumeMounts:
        - name: logs
          mountPath: /var/log
      resources:
        requests:
          cpu: 10m
          memory: 16Mi
        limits:
          memory: 32Mi
    - name: legacy-tailer
      image: busybox:1.37
      command: ["sh", "-c", "tail -n+1 -F /var/log/app.log"]
      volumeMounts:
        - name: logs
          mountPath: /var/log
      resources:
        requests:
          cpu: 10m
          memory: 16Mi
        limits:
          memory: 32Mi
  volumes:
    - name: logs
      emptyDir: {}
EOF
kubectl apply -f /opt/course/cka-q59-sidecar.yaml
