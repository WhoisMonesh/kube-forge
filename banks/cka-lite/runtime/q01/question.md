### Incident Ticket: CI-101 — Over-Privileged Pipeline ServiceAccount

An internal RBAC audit flagged the CI automation ServiceAccount `{{.sa}}` in namespace `{{.namespace}}`. The pipeline only needs to **inspect** pods during deployment verification, yet its bound Role `{{.role}}` currently permits a destructive verb.

- **Namespace:** `{{.namespace}}`
- **ServiceAccount:** `{{.sa}}`
- **Role / RoleBinding:** `{{.role}}` / `{{.role}}-binding`
- **Staged manifest:** `/opt/course/cka-q01-rbac.yaml`

**Acceptance criteria:**
- `{{.sa}}` exists in `{{.namespace}}` and can `list` (and `get`) `pods` in `{{.namespace}}`.
- `{{.sa}}` is **denied** `delete` on `pods` in `{{.namespace}}`.
- Keep the staged manifest `/opt/course/cka-q01-rbac.yaml` in sync with the cluster state.
