#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course/capstone/cap15
cat <<'KF_EOF_CAP15' > /opt/course/capstone/cap15/values-prod.yaml
replicaCount: 1
env: {{.env}}
ingress:
  enabled: true
  tls:
    enabled: false
resources:
  limits:
    memory: 64Mi
KF_EOF_CAP15
cat <<'KF_EOF_CAP15' > /opt/course/capstone/cap15/kustomization.yaml
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
namespace: staging
resources:
  - ../../base
KF_EOF_CAP15
cat <<'KF_RUNBOOK_CAP15' > /opt/course/capstone/cap15/INCIDENT_RUNBOOK.md
# Alert: GitOpsValuesOverlayDrift (SEV-1) | PagerDuty #PD-9482

- **Scenario ID:** `cap15`
- **Workspace:** `/opt/course/capstone/cap15`
- **Bridge Channel:** `#inc-cap15-war-room`

## Incident Timeline
1) Drift controller detected production Helm values scaled down to 1 replica with TLS disabled and 64Mi memory.
2) Kustomize overlay targeted staging namespace instead of {{.env}}.

## Triage Checklist
1. Inspect every staged configuration file in `/opt/course/capstone/cap15` and review `diagnostics.log`.
2. Apply minimal, surgical in-place edits (never truncate manifests to stubs).
3. Verify zero broken tokens remain and click **Check Task** (`Save & Re-check`).
4. Export your Post-Incident Review (`Export PIR (.md)`) after achieving `10/10`.
KF_RUNBOOK_CAP15
cat <<'KF_LOGS_CAP15' > /opt/course/capstone/cap15/diagnostics.log
=== kube-forge live incident capture (cap15) ===
DRIFT helm/values-prod.yaml: replicaCount=1 (target {{.replicas}}), ingress.tls.enabled=false, limits.memory=64Mi
DRIFT kustomize/kustomization.yaml: namespace=staging (target {{.env}})
KF_LOGS_CAP15
