### Audit Finding: RBAC-128 — Discovery Identity Can Delete Endpoints

`ServiceAccount/{{.sa}}` in namespace `{{.namespace}}` only needs read-only service discovery on `endpoints`, not deletion rights.

- **Namespace / SA:** `{{.namespace}}` / `{{.sa}}`
- **Staged manifest:** `/opt/course/cks-q28-ep-rbac.yaml`

**Acceptance criteria:**
- `{{.sa}}` can `get` `endpoints` and is **denied** `delete` on `endpoints` in `{{.namespace}}`.
