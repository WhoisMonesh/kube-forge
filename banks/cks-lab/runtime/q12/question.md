### Migration Ticket: PSA-112 — Enable Restricted Audit and Warn Dry-Run Labels

Before flipping `Namespace/{{.namespace}}` to `enforce: restricted`, enable `restricted` dry-run reporting on both `warn` and `audit` labels.

- **Namespace:** `{{.namespace}}`

**Acceptance criteria:**
- Both `pod-security.kubernetes.io/warn` and `pod-security.kubernetes.io/audit` equal `restricted`.
- Remove `baseline` entries from the live cluster resource.
