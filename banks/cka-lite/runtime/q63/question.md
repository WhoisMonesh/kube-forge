### Incident Ticket: CFG-263 — Pod Stuck in CreateContainerConfigError

`Pod/{{.pod}}` in namespace `{{.namespace}}` fails to start because its `API_KEY` environment variable references a Secret name that does not exist.

- **Namespace:** `{{.namespace}}`
- **Secret:** `{{.secret}}`
- **Pod:** `{{.pod}}`
- **Staged manifest:** `/opt/course/cka-q63-secret-env.yaml`

**Acceptance criteria:**
- `Secret/{{.secret}}` exists in `{{.namespace}}`.
- `Pod/{{.pod}}` reads `API_KEY` via `secretKeyRef.name: {{.secret}}`.
