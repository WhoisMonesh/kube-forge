#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course/capstone/cap09
cat <<'KF_EOF_CAP09' > /opt/course/capstone/cap09/role.yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: {{.sa}}-role
  namespace: {{.namespace}}
rules:
  - apiGroups: ["*"]
    resources: ["*"]
    verbs: ["*"]
KF_EOF_CAP09
cat <<'KF_EOF_CAP09' > /opt/course/capstone/cap09/sa.yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: {{.sa}}
  namespace: {{.namespace}}
automountServiceAccountToken: true
KF_EOF_CAP09
cat <<'KF_EOF_CAP09' > /opt/course/capstone/cap09/binding.yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: {{.sa}}-bind
  namespace: {{.namespace}}
subjects:
  - kind: ServiceAccount
    name: wrong-sa
    namespace: {{.namespace}}
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: {{.sa}}-role
KF_EOF_CAP09
cat <<'KF_RUNBOOK_CAP09' > /opt/course/capstone/cap09/INCIDENT_RUNBOOK.md
# Alert: WildcardRBACEscalation (SEV-1) | PagerDuty #PD-9448

- **Scenario ID:** `cap09`
- **Workspace:** `/opt/course/capstone/cap09`
- **Bridge Channel:** `#inc-cap09-war-room`

## Incident Timeline
1) Security audit detected Role {{.sa}}-role granting *:*/* inside {{.namespace}}.
2) ServiceAccount {{.sa}} automounts bearer token unnecessarily while RoleBinding targets wrong-sa.

## Triage Checklist
1. Inspect every staged configuration file in `/opt/course/capstone/cap09` and review `diagnostics.log`.
2. Apply minimal, surgical in-place edits (never truncate manifests to stubs).
3. Verify zero broken tokens remain and click **Check Task** (`Save & Re-check`).
4. Export your Post-Incident Review (`Export PIR (.md)`) after achieving `10/10`.
KF_RUNBOOK_CAP09
cat <<'KF_LOGS_CAP09' > /opt/course/capstone/cap09/diagnostics.log
=== kube-forge live incident capture (cap09) ===
RBAC-AUDIT-01 HIGH: Role/{{.sa}}-role contains wildcard apiGroups=["*"], resources=["*"], verbs=["*"]
RBAC-AUDIT-02 MEDIUM: ServiceAccount/{{.sa}} automountServiceAccountToken=true
RBAC-AUDIT-03 HIGH: RoleBinding/{{.sa}}-bind references missing subject wrong-sa
KF_LOGS_CAP09

# Seed live Kubernetes resources for terminal/k3s/noVNC inspection (non-fatal if admission rejects broken incident fields).
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f - || true
kubectl apply -f /opt/course/capstone/cap09/role.yaml || true
kubectl apply -f /opt/course/capstone/cap09/sa.yaml || true
kubectl apply -f /opt/course/capstone/cap09/binding.yaml || true
