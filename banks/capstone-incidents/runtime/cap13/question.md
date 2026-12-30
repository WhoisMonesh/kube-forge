# SEV-1 Alert: SEV-1 StatefulSet Database PVC Pending & StorageClass Mismatch

Primary database StatefulSet in `{{.namespace}}` is stuck `Pending` because its volume claim references a deleted StorageClass and wrong access mode, while data retention is set to `Delete`.

## Staged Incident Files
- `/opt/course/capstone/cap13/storageclass.yaml`
- `/opt/course/capstone/cap13/statefulset.yaml`

- `/opt/course/capstone/cap13/INCIDENT_RUNBOOK.md` *(incident timeline & triage runbook)*
- `/opt/course/capstone/cap13/diagnostics.log` *(live failure logs & audit events)*

## Acceptance Criteria
- `storageclass.yaml`: set `reclaimPolicy: Retain` and `volumeBindingMode: WaitForFirstConsumer`.
- `statefulset.yaml`: set `serviceName: postgres-hl`, `accessModes: ["ReadWriteOnce"]`, and `storageClassName: {{.sc}}`.
