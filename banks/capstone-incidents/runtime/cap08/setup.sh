#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course/capstone/cap08
cat <<'KF_EOF_CAP08' > /opt/course/capstone/cap08/pdb.yaml
apiVersion: policy/v1
kind: PodDisruptionBudget
metadata:
  name: {{.app}}-pdb
  namespace: {{.namespace}}
spec:
  minAvailable: 100%
  selector:
    matchLabels:
      app: {{.app}}
KF_EOF_CAP08
cat <<'KF_EOF_CAP08' > /opt/course/capstone/cap08/priorityclass.yaml
apiVersion: scheduling.k8s.io/v1
kind: PriorityClass
metadata:
  name: {{.app}}-critical
value: 10
globalDefault: true
description: Critical ingress priority class
KF_EOF_CAP08
cat <<'KF_RUNBOOK_CAP08' > /opt/course/capstone/cap08/INCIDENT_RUNBOOK.md
# Alert: NodeDrainDeadlock (SEV-1) | PagerDuty #PD-9443

- **Scenario ID:** `cap08`
- **Workspace:** `/opt/course/capstone/cap08`
- **Bridge Channel:** `#inc-cap08-war-room`

## Incident Timeline
1) Cluster upgrade drain stalled on {{.app}} pods in {{.namespace}}.
2) Eviction API returned HTTP 429 Too Many Requests because PDB enforces minAvailable: 100%.
3) PriorityClass had globalDefault: true with low value 10.

## Triage Checklist
1. Inspect every staged configuration file in `/opt/course/capstone/cap08` and review `diagnostics.log`.
2. Apply minimal, surgical in-place edits (never truncate manifests to stubs).
3. Verify zero broken tokens remain and click **Check Task** (`Save & Re-check`).
4. Export your Post-Incident Review (`Export PIR (.md)`) after achieving `10/10`.
KF_RUNBOOK_CAP08
cat <<'KF_LOGS_CAP08' > /opt/course/capstone/cap08/diagnostics.log
=== kube-forge live incident capture (cap08) ===
error when evicting pods/{{.app}}-0 -n {{.namespace}}: Cannot evict pod as it would violate the pod's disruption budget (minAvailable=100%)
Warning  PriorityDrift  PriorityClass/{{.app}}-critical marked globalDefault=true (value=10)
KF_LOGS_CAP08

# Seed live Kubernetes resources for terminal/k3s/noVNC inspection (non-fatal if admission rejects broken incident fields).
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f - || true
kubectl apply -f /opt/course/capstone/cap08/priorityclass.yaml || true
kubectl apply -f /opt/course/capstone/cap08/pdb.yaml || true
