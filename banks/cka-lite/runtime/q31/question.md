### Audit Finding: RBAC-231 — ConfigMap Writer Role Allows Deletion

Automation ServiceAccount `{{.sa}}` in namespace `{{.namespace}}` needs to create and update ConfigMaps, but must never be allowed to delete them.

- **Namespace:** `{{.namespace}}`
- **ServiceAccount / Role:** `{{.sa}}` / `{{.sa}}-role`
- **Staged manifest:** `/opt/course/cka-q31-cm-rbac.yaml`

**Acceptance criteria:**
- `{{.sa}}` can `create` `configmaps` in `{{.namespace}}`.
- `{{.sa}}` is **denied** `delete` on `configmaps` in `{{.namespace}}`.
