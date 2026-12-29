### Incident Ticket: STO-256 — StatefulSet Headless DNS Service Mismatch

`StatefulSet/{{.sts}}` in namespace `{{.namespace}}` cannot resolve stable pod DNS hostnames because its `serviceName` points to a nonexistent headless Service.

- **Namespace:** `{{.namespace}}`
- **StatefulSet:** `{{.sts}}`
- **Correct headless Service:** `{{.sts}}-svc`

**Acceptance criteria:**
- `StatefulSet/{{.sts}}` exists and references `serviceName: {{.sts}}-svc`.
- `wrong-headless-svc` is removed from the live cluster resource.
