### Change Ticket: API-237 — Apply Staged BackupSchedule CRD

The platform backup operator failed to start because `CustomResourceDefinition/backupschedules.{{.group}}` has not been registered in the cluster yet. The reviewed manifest is already staged on disk.

- **CRD Name:** `backupschedules.{{.group}}`
- **Staged manifest:** `/opt/course/cka-q37-crd.yaml`

**Acceptance criteria:**
- `CustomResourceDefinition/backupschedules.{{.group}}` is registered and present in the cluster.
- Manifest remains intact at `/opt/course/cka-q37-crd.yaml`.
