### Incident Ticket: OBS-602 — Pod Fails Both Health Probes

`Pod/{{.pod}}` in namespace `{{.namespace}}` runs an `nginx` server configured via `ConfigMap/{{.pod}}-nginx` serving `/healthz` on port `8080`. However, both its liveness and readiness probes are misconfigured.

- **Namespace:** `{{.namespace}}`
- **Pod:** `{{.pod}}`
- **ConfigMap:** `{{.pod}}-nginx`

**Acceptance criteria:**
- `livenessProbe.httpGet.path` checks the live health endpoint (`/healthz`) with no broken path remaining.
- `readinessProbe.httpGet.port` targets the actual listening port (`8080`).
- `Pod/{{.pod}}` stays in `Running` phase.
