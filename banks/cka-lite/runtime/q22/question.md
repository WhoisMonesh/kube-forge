### Incident Ticket: INC-442 — Repeated OOMKilled Restarts on Deployment

`Deployment/{{.dep}}` in namespace `{{.namespace}}` is hitting its cgroup memory ceiling under normal traffic and getting terminated with `OOMKilled`.

- **Namespace:** `{{.namespace}}`
- **Deployment:** `{{.dep}}`
- **Required container memory limit:** `128Mi`

**Acceptance criteria:**
- Container `app` in `Deployment/{{.dep}}` has `resources.limits.memory` set to `128Mi`.
