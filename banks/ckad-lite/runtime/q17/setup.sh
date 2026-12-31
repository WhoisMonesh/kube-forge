#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/ckad-q17-job.yaml
apiVersion: batch/v1
kind: Job
metadata:
  name: {{.job}}
  namespace: {{.namespace}}
spec:
  completions: 4
  parallelism: 2
  completionMode: NonIndexed
  backoffLimit: 2
  template:
    spec:
      restartPolicy: Never
      containers:
        - name: importer
          image: busybox:1.37
          command: ["sh", "-c", "echo importing partition ${JOB_COMPLETION_INDEX:-0} of 4; sleep 2"]
          resources:
            requests:
              cpu: 10m
              memory: 16Mi
            limits:
              memory: 64Mi
EOF
kubectl apply -f /opt/course/ckad-q17-job.yaml
