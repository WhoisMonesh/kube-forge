### Security Ticket: CFG-127 — Lock Down Authentication ConfigMap Against Tampering

`ConfigMap/{{.cm}}` in namespace `{{.namespace}}` stores identity-provider configuration and should be immutable to prevent runtime modification and reduce API server watch load.

- **Namespace / ConfigMap:** `{{.namespace}}` / `{{.cm}}`
- **Staged manifest:** `/opt/course/cks-q27-imm-cm.yaml`

**Acceptance criteria:**
- `ConfigMap/{{.cm}}` sets `immutable: true`.
