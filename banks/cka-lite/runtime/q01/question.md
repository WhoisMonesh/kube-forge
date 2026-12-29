### Incident Ticket: CI-101 — Over-Privileged Pipeline Identity

A security audit flagged `ServiceAccount/{{.sa}}` in namespace `{{.namespace}}`. The CI verification pipeline needs read-only access to inspect pods and fetch pod logs, yet `Role/{{.role}}` currently grants a destructive verb and omits log-read access.

- **Namespace:** `{{.namespace}}`
- **ServiceAccount:** `{{.sa}}`
- **Role / RoleBinding:** `{{.role}}` / `{{.role}}-binding`

**Acceptance criteria:**
- `{{.sa}}` exists in `{{.namespace}}`.
- `{{.sa}}` can `list` `pods` and `get` `pods/log` in `{{.namespace}}`.
- `{{.sa}}` is **denied** `delete` on `pods` and **denied** `get` on `secrets` in `{{.namespace}}`.
