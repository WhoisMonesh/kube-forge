### Change Ticket: OPS-312 — Scale Worker Capacity Before Peak Window

Traffic forecasts show that `Deployment/{{.app}}` in namespace `{{.namespace}}` is under-provisioned with only 1 running pod ahead of today's peak batch window.

- **Namespace:** `{{.namespace}}`
- **Deployment:** `{{.app}}`
- **Required replicas:** `{{.replicas}}`
- **Staged manifest:** `/opt/course/cka-q03-deploy.yaml`

**Acceptance criteria:**
- `Deployment/{{.app}}` has `{{.replicas}}` desired and ready replicas.
- `/opt/course/cka-q03-deploy.yaml` matches the scaled replica count.
