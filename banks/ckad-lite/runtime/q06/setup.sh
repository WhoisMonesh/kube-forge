#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create ns {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/ckad-q06-{{.job}}.yaml
apiVersion: batch/v1
kind: Job
metadata:
  name: {{.job}}
  namespace: {{.namespace}}
  labels:
    app.kubernetes.io/component: batch
spec:
  completions: 1
  parallelism: 1
  backoffLimit: 3
  template:
    metadata:
      labels:
        job-name: {{.job}}
    spec:
      restartPolicy: Never
      containers:
        - name: calc
          image: busybox:1.37
          command: ["sh", "-c", "echo batch-complete && sleep 1"]
          resources:
            requests: { cpu: "25m", memory: "32Mi" }
            limits: { memory: "64Mi" }
EOF
kubectl apply -f /opt/course/ckad-q06-{{.job}}.yaml
