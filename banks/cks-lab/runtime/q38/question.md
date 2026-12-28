### Security Ticket: SEC-138 — Read-Only RootFS with Isolated `/tmp` Scratch Space

`Pod/{{.pod}}` in namespace `{{.namespace}}` runs writable and mounts its `emptyDir` scratch volume at `/opt/bad-tmp` instead of `/tmp`.

- **Namespace / Pod:** `{{.namespace}}` / `{{.pod}}`
- **Staged manifest:** `/opt/course/cks-q38-tmp.yaml`

**Acceptance criteria:**
- Enforce `readOnlyRootFilesystem: true` and mount `scratch` at `/tmp`.
