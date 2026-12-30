#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course/capstone/cap07
cat <<'KF_EOF_CAP07' > /opt/course/capstone/cap07/encryption-config.yaml
apiVersion: apiserver.config.k8s.io/v1
kind: EncryptionConfiguration
resources:
  - resources:
      - secrets
    providers:
      - identity: {}
      - {{.provider}}:
          keys:
            - name: primary-key
              secret: ZG9udHVzZXRoaXNrZXlpbnByb2R1Y3Rpb24xMjM0NTY=
KF_EOF_CAP07
cat <<'KF_EOF_CAP07' > /opt/course/capstone/cap07/etcd-backup.service
[Unit]
Description=Nightly etcd snapshot backup

[Service]
Type=oneshot
Environment=ETCDCTL_API=2
Environment=RETENTION=0d
ExecStart=/usr/local/bin/etcdutl snapshot save /var/backups/etcd/snap.db
KF_EOF_CAP07
cat <<'KF_RUNBOOK_CAP07' > /opt/course/capstone/cap07/INCIDENT_RUNBOOK.md
# Alert: EtcdEncryptionComplianceFailure (SEV-1) | PagerDuty #PD-9440

- **Scenario ID:** `cap07`
- **Workspace:** `/opt/course/capstone/cap07`
- **Bridge Channel:** `#inc-cap07-war-room`

## Incident Timeline
1) Compliance scan found newly created Secrets persisted as plaintext (`k8s:enc` prefix absent).
2) Nightly etcd snapshot timer failed due to ETCDCTL_API=2 deprecation and RETENTION=0d.

## Triage Checklist
1. Inspect every staged configuration file in `/opt/course/capstone/cap07` and review `diagnostics.log`.
2. Apply minimal, surgical in-place edits (never truncate manifests to stubs).
3. Verify zero broken tokens remain and click **Check Task** (`Save & Re-check`).
4. Export your Post-Incident Review (`Export PIR (.md)`) after achieving `10/10`.
KF_RUNBOOK_CAP07
cat <<'KF_LOGS_CAP07' > /opt/course/capstone/cap07/diagnostics.log
=== kube-forge live incident capture (cap07) ===
AUDIT-ENC-001 CRITICAL: identity provider listed first in EncryptionConfiguration; secrets stored unencrypted
etcd-backup.service: Warning: ETCDCTL_API=2 is incompatible with etcdutl snapshot save (expected 3)
etcd-backup.service: RETENTION=0d immediately prunes saved snapshot files
KF_LOGS_CAP07
