### Security Ticket: SEC-121 — Seal ServiceAccount Against Token Automounting

`ServiceAccount/{{.sa}}` in namespace `{{.namespace}}` is assigned to isolated worker pods and must not automatically project API tokens into them.

- **Namespace / SA:** `{{.namespace}}` / `{{.sa}}`
- **Staged manifest:** `/opt/course/cks-q21-sa-sealed.yaml`

**Acceptance criteria:**
- `ServiceAccount/{{.sa}}` has `automountServiceAccountToken: false`.
