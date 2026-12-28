### Reliability Ticket: OBS-156 — Security Agent Pod Never Becomes Ready

`Pod/{{.pod}}` in namespace `{{.namespace}}` fails its HTTP readiness probe against `/broken-ready`.

- **Namespace / Pod:** `{{.namespace}}` / `{{.pod}}`
- **Healthy path:** `/`
- **Staged manifest:** `/opt/course/cks-q56-agent.yaml`

**Acceptance criteria:**
- Update `readinessProbe.httpGet.path` to `/` and recreate `Pod/{{.pod}}`.
