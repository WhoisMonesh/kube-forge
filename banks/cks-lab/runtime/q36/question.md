### Security Finding: SEC-136 — Container Root Filesystem Is Writable

`Pod/{{.pod}}` in namespace `{{.namespace}}` allows writes directly into the container root filesystem.

- **Namespace / Pod:** `{{.namespace}}` / `{{.pod}}`
- **Staged manifest:** `/opt/course/cks-q36-ro.yaml`

**Acceptance criteria:**
- Enforce `readOnlyRootFilesystem: true` on `Pod/{{.pod}}`.
