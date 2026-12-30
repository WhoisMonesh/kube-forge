# Compliance Audit Finding: SEV-1 etcd Snapshot Config & Encryption Provider Drift

Pre-upgrade etcd audit flagged unencrypted Secrets at rest and a broken automated backup systemd timer (`retention={{.retention}}`).

## Staged Incident Files
- `/opt/course/capstone/cap07/encryption-config.yaml`
- `/opt/course/capstone/cap07/etcd-backup.service`

- `/opt/course/capstone/cap07/INCIDENT_RUNBOOK.md` *(incident timeline & triage runbook)*
- `/opt/course/capstone/cap07/diagnostics.log` *(live failure logs & audit events)*

## Acceptance Criteria
- `encryption-config.yaml`: place `{{.provider}}` as the primary (first) provider ahead of `identity`.
- `etcd-backup.service`: set `ETCDCTL_API=3` and `RETENTION={{.retention}}`.
