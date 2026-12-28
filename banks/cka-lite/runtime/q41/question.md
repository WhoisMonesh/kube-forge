### Governance Ticket: GOV-241 — Operations Namespace Ownership Metadata Drift

`Namespace/{{.namespace}}` was bootstrapped with placeholder ownership metadata and wrong tier annotation. Update it to match production CMDB standards.

- **Namespace:** `{{.namespace}}`
- **Required label:** `owner={{.owner}}`
- **Required annotation:** `tier=core`
- **Staged manifest:** `/opt/course/cka-q41-ops-ns.yaml`

**Acceptance criteria:**
- `Namespace/{{.namespace}}` has label `owner={{.owner}}` and annotation `tier=core`.
- Placeholder values are removed from `/opt/course/cka-q41-ops-ns.yaml`.
