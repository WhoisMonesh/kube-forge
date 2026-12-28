### Audit Finding: RBAC-229 — Storage Auditor Can Delete PersistentVolumes

The storage auditing ServiceAccount `{{.sa}}` in namespace `{{.namespace}}` should only **read** `persistentvolumes` and `storageclasses`, but its bound ClusterRole `{{.sa}}-role` grants a destructive verb on PersistentVolumes.

- **ServiceAccount:** `{{.namespace}}/{{.sa}}`
- **ClusterRole:** `{{.sa}}-role`
- **Staged manifest:** `/opt/course/cka-q29-pv-rbac.yaml`

**Acceptance criteria:**
- `{{.sa}}` can `list` `persistentvolumes` (and `storageclasses`).
- `{{.sa}}` is **denied** `delete` on `persistentvolumes`.
