### Security Ticket: SUP-149 — Prevent Stale Cached Image Reuse on Shared Nodes

`Pod/{{.pod}}` in namespace `{{.namespace}}` uses `imagePullPolicy: Never`, bypassing registry authorization checks on node cache hits.

- **Namespace / Pod:** `{{.namespace}}` / `{{.pod}}`

**Acceptance criteria:**
- Set `imagePullPolicy: Always` on `Pod/{{.pod}}`.
