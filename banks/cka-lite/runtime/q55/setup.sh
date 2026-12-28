#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/cka-q55-cronjob.yaml
apiVersion: batch/v1
kind: CronJob
metadata:
  name: {{.cj}}
  namespace: {{.namespace}}
  labels:
    app: {{.cj}}
spec:
  schedule: "*/5 * * * *"
  concurrencyPolicy: Allow
  jobTemplate:
    spec:
      template:
        spec:
          restartPolicy: OnFailure
          containers:
            - name: sync
              image: busybox:1.37
              command: ["sh", "-c", "echo sync"]
              resources:
                requests:
                  cpu: 10m
                  memory: 16Mi
                limits:
                  memory: 32Mi
EOF
kubectl apply -f /opt/course/cka-q55-cronjob.yaml
