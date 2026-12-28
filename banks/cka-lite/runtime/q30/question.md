### Audit Finding: RBAC-230 — Excessive Secret Deletion Privilege

ServiceAccount `{{.sa}}` in namespace `{{.namespace}}` only needs read-only access to `secrets`, yet its Role `{{.sa}}-role` currently allows deleting them.

- **Namespace:** `{{.namespace}}`
- **ServiceAccount / Role:** `{{.sa}}` / `{{.sa}}-role`
- **Staged manifest:** `/opt/course/cka-q30-secret-rbac.yaml`

**Acceptance criteria:**
- `{{.sa}}` can `get` `secrets` in `{{.namespace}}`.
- `{{.sa}}` is **denied** `delete` on `secrets` in `{{.namespace}}`.
