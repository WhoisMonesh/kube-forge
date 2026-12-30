#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course/capstone/cap16
cat <<'KF_EOF_CAP16' > /opt/course/capstone/cap16/cronjob.yaml
apiVersion: batch/v1
kind: CronJob
metadata:
  name: db-backup
  namespace: {{.namespace}}
spec:
  schedule: "* * * * *"
  concurrencyPolicy: Allow
  failedJobsHistoryLimit: 100
  successfulJobsHistoryLimit: 50
KF_EOF_CAP16
