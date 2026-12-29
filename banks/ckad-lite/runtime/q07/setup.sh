#!/usr/bin/env bash
set -euo pipefail
kubectl create ns {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl apply -f - <<'EOF'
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
