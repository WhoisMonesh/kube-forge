### Change Ticket: STO-104 — Under-Sized PersistentVolumeClaim Request

The stateful workload onboarding into namespace `{{.namespace}}` requires `{{.size}}` of persistent storage, but the staged PersistentVolumeClaim `{{.pvc}}` was provisioned requesting only `256Mi`.

- **Namespace:** `{{.namespace}}`
- **PVC:** `{{.pvc}}`
- **Required storage request:** `{{.size}}` (`ReadWriteOnce`)

**Acceptance criteria:**
- `PersistentVolumeClaim/{{.pvc}}` exists in `{{.namespace}}` requesting `{{.size}}`.
