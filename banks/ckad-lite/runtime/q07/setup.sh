#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create ns {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/ckad-q07-{{.cron}}.yaml
apiVersion: batch/v1
kind: CronJob
metadata:
  name: {{.cron}}
  namespace: {{.namespace}}
  labels:
    app.kubernetes.io/component: scheduler
spec:
  schedule: "0 0 1 1 *"
  concurrencyPolicy: Forbid
  successfulJobsHistoryLimit: 2
  failedJobsHistoryLimit: 1
  jobTemplate:
    spec:
      template:
        spec:
          restartPolicy: OnFailure
          containers:
            - name: runner
              image: busybox:1.37
              command: ["sh", "-c", "date && echo tick"]
              resources:
                requests: { cpu: "20m", memory: "32Mi" }
EOF
kubectl apply -f /opt/course/ckad-q07-{{.cron}}.yaml
