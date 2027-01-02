#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course/capstone/cap18
cat <<'KF_EOF_CAP18' > /opt/course/capstone/cap18/hpa.yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: {{.app}}-hpa
  namespace: {{.namespace}}
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: old-search-v0
  minReplicas: 1
  maxReplicas: 1
  metrics:
    - type: Resource
      resource:
        name: cpu
        target:
          type: Utilization
          averageUtilization: 5
KF_EOF_CAP18
cat <<'KF_RUNBOOK_CAP18' > /opt/course/capstone/cap18/INCIDENT_RUNBOOK.md
# Alert: HPAScaleTargetMissing (SEV-2) | PagerDuty #PD-9495

- **Scenario ID:** `cap18`
- **Workspace:** `/opt/course/capstone/cap18`
- **Bridge Channel:** `#inc-cap18-war-room`

## Incident Timeline
1) Peak traffic latency doubled while {{.app}}-hpa in {{.namespace}} remained pinned at 1 replica.
2) scaleTargetRef points at retired Deployment old-search-v0; maxReplicas=1 and CPU target=5%.

## Triage Checklist
1. Inspect every staged configuration file in `/opt/course/capstone/cap18` and review `diagnostics.log`.
2. Apply minimal, surgical in-place edits (never truncate manifests to stubs).
3. Verify zero broken tokens remain and click **Check Task** (`Save & Re-check`).
4. Export your Post-Incident Review (`Export PIR (.md)`) after achieving `10/10`.
KF_RUNBOOK_CAP18
cat <<'KF_LOGS_CAP18' > /opt/course/capstone/cap18/diagnostics.log
=== kube-forge live incident capture (cap18) ===
Warning  FailedGetScale  horizontal-pod-autoscaler  deployments.apps "old-search-v0" not found
Warning  ThrashConfig    minReplicas=1, maxReplicas=1, averageUtilization=5%
KF_LOGS_CAP18

# Seed live Kubernetes resources for terminal/k3s/noVNC inspection (non-fatal if admission rejects broken incident fields).
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f - || true
kubectl apply -f /opt/course/capstone/cap18/hpa.yaml || true
