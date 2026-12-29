### Incident Ticket: APP-512 — Web Pod Never Becomes Ready

`Pod/{{.pod}}` in namespace `{{.namespace}}` is failing to start and customers see 502 errors. Fixing only the first visible failure will reveal a second configuration fault preventing readiness.

- **Namespace:** `{{.namespace}}`
- **Pod:** `{{.pod}}`
- **Approved container image:** `{{.image}}`

**Acceptance criteria:**
- `Pod/{{.pod}}` uses image `{{.image}}` and no broken tag remains.
- The readiness probe targets the container's actual listening port (`8080`).
- `Pod/{{.pod}}` reaches `Running` phase and passes readiness.
