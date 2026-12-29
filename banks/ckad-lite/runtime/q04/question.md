### Incident Ticket: CKAD-104 — Liveness Probe Keeps Killing Pod

`Pod/{{.pod}}` in namespace `{{.namespace}}` runs an `nginx` server configured via `ConfigMap/{{.pod}}-cfg` exposing `{{.path}}` on port `8080`. The liveness probe is misconfigured on both path and port.

- **Namespace:** `{{.namespace}}`
- **Pod:** `{{.pod}}`
- **Expected liveness path:** `{{.path}}`

**Acceptance criteria:**
- `livenessProbe.httpGet.path` points to `{{.path}}` with no broken path remaining.
- `livenessProbe.httpGet.port` targets container port `8080`.
- `Pod/{{.pod}}` is `Running`.
