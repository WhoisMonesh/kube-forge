#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course/capstone/cap05
cat <<'KF_EOF_CAP05' > /opt/course/capstone/cap05/kube-apiserver.yaml
apiVersion: v1
kind: Pod
metadata:
  name: kube-apiserver
  namespace: kube-system
  labels:
    component: kube-apiserver
    node: {{.node}}
spec:
  hostNetwork: true
  containers:
    - name: kube-apiserver
      image: registry.k8s.io/kube-apiserver:v1.34.0
      command:
        - kube-apiserver
        - --etcd-servers=https://127.0.0.1:2399
        - --anonymous-auth=true
        - --authorization-mode=AlwaysAllow
        - --tls-cert-file=/etc/kubernetes/pki/apiserver.crt
KF_EOF_CAP05
cat <<'KF_EOF_CAP05' > /opt/course/capstone/cap05/pki-audit.json
{
  "node": "{{.node}}",
  "keyMode": "0644",
  "owner": "nobody:nogroup"
}
KF_EOF_CAP05
cat <<'KF_RUNBOOK_CAP05' > /opt/course/capstone/cap05/INCIDENT_RUNBOOK.md
# Alert: ControlPlaneAPIUnreachable (SEV-1) | PagerDuty #PD-9430

- **Scenario ID:** `cap05`
- **Workspace:** `/opt/course/capstone/cap05`
- **Bridge Channel:** `#inc-cap05-war-room`

## Incident Timeline
1) 06:15:02Z Maintenance window certificate rotation ran on {{.node}}.
2) 06:15:28Z kube-apiserver failed connecting to https://127.0.0.1:2399.
3) 06:15:51Z CIS benchmark scanner raised CRITICAL for --anonymous-auth=true, --authorization-mode=AlwaysAllow, and 0644 PKI key mode.

## Triage Checklist
1. Inspect every staged configuration file in `/opt/course/capstone/cap05` and review `diagnostics.log`.
2. Apply minimal, surgical in-place edits (never truncate manifests to stubs).
3. Verify zero broken tokens remain and click **Check Task** (`Save & Re-check`).
4. Export your Post-Incident Review (`Export PIR (.md)`) after achieving `10/10`.
KF_RUNBOOK_CAP05
cat <<'KF_LOGS_CAP05' > /opt/course/capstone/cap05/diagnostics.log
=== kube-forge live incident capture (cap05) ===
E1230 06:15:28.119022  1 reflector.go] Failed to connect etcd https://127.0.0.1:2399: dial tcp 127.0.0.1:2399: connect: connection refused
CIS-1.2.1 FAIL: --anonymous-auth must be false
CIS-1.2.6 FAIL: --authorization-mode must include Node,RBAC
CIS-1.1.14 FAIL: /etc/kubernetes/pki/apiserver.key permissions 0644 (must be 0600 root:root)
KF_LOGS_CAP05
