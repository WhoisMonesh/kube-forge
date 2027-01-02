#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course/capstone/cap17
cat <<'KF_EOF_CAP17' > /opt/course/capstone/cap17/deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{.app}}
  namespace: {{.namespace}}
  labels:
    app: {{.app}}
spec:
  replicas: 2
  selector:
    matchLabels:
      app: {{.app}}
  template:
    metadata:
      labels:
        app: {{.app}}
    spec:
      containers:
        - name: api
          image: nginx:1.27-alpine
          ports:
            - containerPort: 80
          resources:
            limits:
              memory: 16Mi
KF_EOF_CAP17
cat <<'KF_EOF_CAP17' > /opt/course/capstone/cap17/quota.yaml
apiVersion: v1
kind: ResourceQuota
metadata:
  name: tenant-quota
  namespace: {{.namespace}}
spec:
  hard:
    pods: "1"
    limits.memory: 128Mi
KF_EOF_CAP17
cat <<'KF_RUNBOOK_CAP17' > /opt/course/capstone/cap17/INCIDENT_RUNBOOK.md
# Alert: PaymentPodOOMAndQuotaFull (SEV-1) | PagerDuty #PD-9491

- **Scenario ID:** `cap17`
- **Workspace:** `/opt/course/capstone/cap17`
- **Bridge Channel:** `#inc-cap17-war-room`

## Incident Timeline
1) {{.app}} pods in {{.namespace}} terminated with exit code 137 (OOMKilled) at 16Mi limit.
2) Rolling updates blocked by ResourceQuota tenant-quota (pods=1, limits.memory=128Mi).

## Triage Checklist
1. Inspect every staged configuration file in `/opt/course/capstone/cap17` and review `diagnostics.log`.
2. Apply minimal, surgical in-place edits (never truncate manifests to stubs).
3. Verify zero broken tokens remain and click **Check Task** (`Save & Re-check`).
4. Export your Post-Incident Review (`Export PIR (.md)`) after achieving `10/10`.
KF_RUNBOOK_CAP17
cat <<'KF_LOGS_CAP17' > /opt/course/capstone/cap17/diagnostics.log
=== kube-forge live incident capture (cap17) ===
Last State: Terminated | Reason: OOMKilled | Exit Code: 137 (limit=16Mi, usage=16Mi)
Error creating: pods "{{.app}}-9f2c" is forbidden: exceeded quota: tenant-quota, requested: pods=1, used: pods=1, limited: pods=1
KF_LOGS_CAP17

# Seed live Kubernetes resources for terminal/k3s/noVNC inspection (non-fatal if admission rejects broken incident fields).
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f - || true
kubectl apply -f /opt/course/capstone/cap17/quota.yaml || true
kubectl apply -f /opt/course/capstone/cap17/deployment.yaml || true
