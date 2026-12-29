### Governance Ticket: GOV-134 — Namespace Missing Approved Environment Label

Admission policies and cost-allocation dashboards skip namespace `{{.namespace}}` because its `env` label is still set to a placeholder value.

- **Namespace:** `{{.namespace}}`
- **Required label:** `env={{.env}}`

**Acceptance criteria:**
- `Namespace/{{.namespace}}` carries label `env={{.env}}`.
