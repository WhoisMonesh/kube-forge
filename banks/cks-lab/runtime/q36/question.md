### Security Finding: SEC-136 — Container Root Filesystem Is Writable

`Pod/{{.pod}}` in namespace `{{.namespace}}` allows writes directly into the container root filesystem.

- **Namespace / Pod:** `{{.namespace}}` / `{{.pod}}`

**Acceptance criteria:**
- Enforce `readOnlyRootFilesystem: true` on `Pod/{{.pod}}`.
