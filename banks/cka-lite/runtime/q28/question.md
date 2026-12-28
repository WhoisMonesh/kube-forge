### Incident Ticket: INC-468 — Service Outage After Accidental Scale-to-Zero

`Deployment/{{.dep}}` in namespace `{{.namespace}}` was scaled down to zero replicas during incident debugging and needs to be restored to full capacity.

- **Namespace:** `{{.namespace}}`
- **Deployment:** `{{.dep}}`
- **Required replica count:** `{{.replicas}}`
- **Staged manifest:** `/opt/course/cka-q28-revive.yaml`

**Acceptance criteria:**
- `Deployment/{{.dep}}` has `{{.replicas}}` ready replicas.
- `/opt/course/cka-q28-revive.yaml` reflects `replicas: {{.replicas}}`.
