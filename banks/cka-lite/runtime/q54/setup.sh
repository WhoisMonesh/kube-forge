#!/usr/bin/env bash
set -euo pipefail
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl apply -f - <<'EOF'
apiVersion: batch/v1
kind: Job
metadata:
  name: {{.job}}
  namespace: {{.namespace}}
  labels:
    app: {{.job}}
spec:
  completions: 1
  parallelism: 1
  template:
    metadata:
      labels:
        app: {{.job}}
    spec:
      restartPolicy: Never
      containers:
        - name: worker
          image: busybox:1.37
          command: ["sh", "-c", "echo processed"]
          resources:
            requests:
              cpu: 10m
              memory: 16Mi
            limits:
              memory: 32Mi
EOF
