### Incident Ticket: INC-442 — Repeated OOMKilled Restarts on Deployment

`Deployment/{{.dep}}` in namespace `{{.namespace}}` is hitting its cgroup memory ceiling under normal traffic and getting terminated with `OOMKilled`.

- **Namespace:** `{{.namespace}}`
- **Deployment:** `{{.dep}}`
- **Required container memory limit:** `128Mi`
- **Staged manifest:** `/opt/course/cka-q22-mem.yaml`

**Acceptance criteria:**
- Container `app` in `Deployment/{{.dep}}` has `resources.limits.memory` set to `128Mi`.
- Staged manifest `/opt/course/cka-q22-mem.yaml` matches live state with `32Mi` removed.
