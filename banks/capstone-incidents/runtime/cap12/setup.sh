#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course/capstone/cap12
cat <<'KF_EOF_CAP12' > /opt/course/capstone/cap12/deploy.yaml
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
      securityContext:
        seccompProfile:
          type: Unconfined
      containers:
        - name: app
          image: ghcr.io/acme/{{.app}}:latest
          ports:
            - containerPort: 8080
KF_EOF_CAP12
cat <<'KF_EOF_CAP12' > /opt/course/capstone/cap12/verify-policy.json
{
  "verifySignatures": false,
  "blockCriticalCVEs": false
}
KF_EOF_CAP12
cat <<'KF_RUNBOOK_CAP12' > /opt/course/capstone/cap12/INCIDENT_RUNBOOK.md
# Alert: SupplyChainGateBlocked (SEV-1) | PagerDuty #PD-9464

- **Scenario ID:** `cap12`
- **Workspace:** `/opt/course/capstone/cap12`
- **Bridge Channel:** `#inc-cap12-war-room`

## Incident Timeline
1) Release promotion blocked for {{.app}} in {{.namespace}}.
2) Deployment uses mutable :latest image tag, Unconfined seccompProfile, and disabled signature/CVE enforcement.

## Triage Checklist
1. Inspect every staged configuration file in `/opt/course/capstone/cap12` and review `diagnostics.log`.
2. Apply minimal, surgical in-place edits (never truncate manifests to stubs).
3. Verify zero broken tokens remain and click **Check Task** (`Save & Re-check`).
4. Export your Post-Incident Review (`Export PIR (.md)`) after achieving `10/10`.
KF_RUNBOOK_CAP12
cat <<'KF_LOGS_CAP12' > /opt/course/capstone/cap12/diagnostics.log
=== kube-forge live incident capture (cap12) ===
GATE-IMG-01 BLOCK: mutable image tag ghcr.io/acme/{{.app}}:latest forbidden in production
GATE-SEC-02 BLOCK: seccompProfile.type=Unconfined (must be RuntimeDefault)
GATE-COSIGN-03 BLOCK: verifySignatures=false, blockCriticalCVEs=false
KF_LOGS_CAP12

# Seed live Kubernetes resources for terminal/k3s/noVNC inspection (non-fatal if admission rejects broken incident fields).
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f - || true
kubectl apply -f /opt/course/capstone/cap12/deploy.yaml || true
