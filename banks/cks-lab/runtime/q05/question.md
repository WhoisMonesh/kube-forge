### Audit Finding: RBAC-105 — ConfigMap Reader Role Leaks Access to Secrets

ServiceAccount `{{.sa}}` in namespace `{{.namespace}}` only requires read access to `configmaps`, but `Role/{{.role}}` also grants read access to `secrets`.

- **Namespace:** `{{.namespace}}`
- **ServiceAccount / Role:** `{{.sa}}` / `{{.role}}`
- **Staged manifest:** `/opt/course/cks-q05-rbac.yaml`

**Acceptance criteria:**
- `{{.sa}}` can `get` `configmaps` in `{{.namespace}}`.
- `{{.sa}}` is **denied** `get` on `secrets` in `{{.namespace}}`.
