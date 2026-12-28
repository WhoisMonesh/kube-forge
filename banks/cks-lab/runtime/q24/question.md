### Audit Finding: RBAC-124 — Log Collector Has Pod Delete Instead of `pods/log`

`ServiceAccount/{{.sa}}` in namespace `{{.namespace}}` needs read access to `pods/log` only, yet its Role currently allows deleting `pods`.

- **Namespace / SA:** `{{.namespace}}` / `{{.sa}}`
- **Staged manifest:** `/opt/course/cks-q24-logs-rbac.yaml`

**Acceptance criteria:**
- `{{.sa}}` can `get` `pods/log` and is **denied** `delete` on `pods` in `{{.namespace}}`.
