### Audit Finding: RBAC-120 — ConfigMap Reader Can Delete ConfigMaps

`ServiceAccount/{{.sa}}` in namespace `{{.namespace}}` needs read-only access to `configmaps`, not deletion rights.

- **Namespace / SA:** `{{.namespace}}` / `{{.sa}}`
- **Staged manifest:** `/opt/course/cks-q20-cm-ro.yaml`

**Acceptance criteria:**
- `{{.sa}}` is **allowed** to `get` `configmaps` and **denied** `delete` on `configmaps` in `{{.namespace}}`.
