#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course/capstone/cap11
cat <<'KF_EOF_CAP11' > /opt/course/capstone/cap11/pod.yaml
apiVersion: v1
kind: Pod
metadata:
  name: {{.app}}
  namespace: {{.namespace}}
spec:
  hostPID: true
  hostNetwork: true
  containers:
    - name: worker
      image: busybox:1.37
      command: ["sleep", "3600"]
      securityContext:
        readOnlyRootFilesystem: false
        allowPrivilegeEscalation: true
KF_EOF_CAP11
cat <<'KF_RUNBOOK_CAP11' > /opt/course/capstone/cap11/INCIDENT_RUNBOOK.md
# Alert: ContainerEscapeExposure (SEV-1) | PagerDuty #PD-9459

- **Scenario ID:** `cap11`
- **Workspace:** `/opt/course/capstone/cap11`
- **Bridge Channel:** `#inc-cap11-war-room`

## Incident Timeline
1) Admission policy rejected {{.app}} in {{.namespace}} for hostPID=true and hostNetwork=true.
2) Writable root filesystem and allowPrivilegeEscalation=true violate baseline pod hardening.

## Triage Checklist
1. Inspect every staged configuration file in `/opt/course/capstone/cap11` and review `diagnostics.log`.
2. Apply minimal, surgical in-place edits (never truncate manifests to stubs).
3. Verify zero broken tokens remain and click **Check Task** (`Save & Re-check`).
4. Export your Post-Incident Review (`Export PIR (.md)`) after achieving `10/10`.
KF_RUNBOOK_CAP11
cat <<'KF_LOGS_CAP11' > /opt/course/capstone/cap11/diagnostics.log
=== kube-forge live incident capture (cap11) ===
SEC-POD-01 CRITICAL: spec.hostPID=true exposes host process namespace
SEC-POD-02 CRITICAL: spec.hostNetwork=true shares host network stack
SEC-POD-03 HIGH: readOnlyRootFilesystem=false & allowPrivilegeEscalation=true
KF_LOGS_CAP11

# Seed live Kubernetes resources for terminal/k3s/noVNC inspection (non-fatal if admission rejects broken incident fields).
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f - || true
kubectl apply -f /opt/course/capstone/cap11/pod.yaml || true
