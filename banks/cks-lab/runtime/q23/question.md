### Audit Finding: RBAC-123 — Strip Secret Deletion from CI ServiceAccount

`ServiceAccount/{{.sa}}` in namespace `{{.namespace}}` needs to read `secrets`, but currently can also delete them.

- **Namespace / SA:** `{{.namespace}}` / `{{.sa}}`

**Acceptance criteria:**
- `{{.sa}}` can `get` `secrets` and is **denied** `delete` on `secrets` in `{{.namespace}}`.
