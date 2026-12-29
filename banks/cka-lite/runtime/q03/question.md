### Change Ticket: OPS-312 — Scale Worker Capacity Before Peak Window

Traffic forecasts show that `Deployment/{{.app}}` in namespace `{{.namespace}}` is under-provisioned with only 1 running pod ahead of today's peak batch window.

- **Namespace:** `{{.namespace}}`
- **Deployment:** `{{.app}}`
- **Required replicas:** `{{.replicas}}`

**Acceptance criteria:**
- `Deployment/{{.app}}` has `{{.replicas}}` desired and ready replicas.
- the live cluster resource matches the scaled replica count.
