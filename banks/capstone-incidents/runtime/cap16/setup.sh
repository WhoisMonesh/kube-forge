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
  jobTemplate:
    spec:
      template:
        metadata:
          labels:
            app: db-backup
        spec:
          restartPolicy: OnFailure
          containers:
            - name: backup
              image: busybox:1.37
              command: ["sh", "-c", "echo backup-run && sleep 2"]
KF_EOF_CAP16
cat <<'KF_RUNBOOK_CAP16' > /opt/course/capstone/cap16/INCIDENT_RUNBOOK.md
# Alert: CronJobStormPileup (SEV-2) | PagerDuty #PD-9486

- **Scenario ID:** `cap16`
- **Workspace:** `/opt/course/capstone/cap16`
- **Bridge Channel:** `#inc-cap16-war-room`

## Incident Timeline
1) Nightly backup CronJob in {{.namespace}} scheduled `* * * * *` with concurrencyPolicy=Allow.
2) Node CPU spiked to 96% with 100 failed + 50 completed Jobs cluttering etcd.

## Triage Checklist
1. Inspect every staged configuration file in `/opt/course/capstone/cap16` and review `diagnostics.log`.
2. Apply minimal, surgical in-place edits (never truncate manifests to stubs).
3. Verify zero broken tokens remain and click **Check Task** (`Save & Re-check`).
4. Export your Post-Incident Review (`Export PIR (.md)`) after achieving `10/10`.
KF_RUNBOOK_CAP16
cat <<'KF_LOGS_CAP16' > /opt/course/capstone/cap16/diagnostics.log
=== kube-forge live incident capture (cap16) ===
Warning  JobStorm  CronJob/db-backup spawned 14 concurrent db-backup-* jobs in last 15m
Warning  HistoryBloat  failedJobsHistoryLimit=100, successfulJobsHistoryLimit=50
KF_LOGS_CAP16

# Seed live Kubernetes resources for terminal/k3s/noVNC inspection (non-fatal if admission rejects broken incident fields).
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f - || true
kubectl apply -f /opt/course/capstone/cap16/cronjob.yaml || true
