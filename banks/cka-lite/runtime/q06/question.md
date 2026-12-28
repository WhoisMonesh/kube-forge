### Change Ticket: STO-104 — Under-Sized PersistentVolumeClaim Request

The stateful workload onboarding into namespace `{{.namespace}}` requires `{{.size}}` of persistent storage, but the staged PersistentVolumeClaim `{{.pvc}}` was provisioned requesting only `256Mi`.

- **Namespace:** `{{.namespace}}`
- **PVC:** `{{.pvc}}`
- **Required storage request:** `{{.size}}` (`ReadWriteOnce`)
- **Staged manifest:** `/opt/course/cka-q06-pvc.yaml`

**Acceptance criteria:**
- `PersistentVolumeClaim/{{.pvc}}` exists in `{{.namespace}}` requesting `{{.size}}`.
- Staged manifest `/opt/course/cka-q06-pvc.yaml` matches the required request and has no `256Mi` drift.
