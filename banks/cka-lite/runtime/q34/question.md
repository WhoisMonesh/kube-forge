### Governance Ticket: GOV-134 — Namespace Missing Approved Environment Label

Admission policies and cost-allocation dashboards skip namespace `{{.namespace}}` because its `env` label is still set to a placeholder value.

- **Namespace:** `{{.namespace}}`
- **Required label:** `env={{.env}}`
- **Staged manifest:** `/opt/course/cka-q34-ns.yaml`

**Acceptance criteria:**
- `Namespace/{{.namespace}}` carries label `env={{.env}}`.
- Staged manifest `/opt/course/cka-q34-ns.yaml` no longer contains `env: unassigned`.
