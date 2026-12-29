### Audit Finding: RBAC-128 — Discovery Identity Can Delete Endpoints

`ServiceAccount/{{.sa}}` in namespace `{{.namespace}}` only needs read-only service discovery on `endpoints`, not deletion rights.

- **Namespace / SA:** `{{.namespace}}` / `{{.sa}}`

**Acceptance criteria:**
- `{{.sa}}` can `get` `endpoints` and is **denied** `delete` on `endpoints` in `{{.namespace}}`.
