### Security Ticket: SEC-212 — Enforce Read-Only RootFS with Writable `/tmp`

`Pod/{{.pod}}` in namespace `{{.namespace}}` was flagged because its container root filesystem is still writable and its `emptyDir` cache volume is mounted at the wrong path.

- **Namespace:** `{{.namespace}}`
- **Pod:** `{{.pod}}`
- **Required mount path:** `/tmp`
- **Staged manifest:** `/opt/course/cka-q25-ro-cache.yaml`

**Acceptance criteria:**
- Container `worker` runs with `readOnlyRootFilesystem: true`.
- The `emptyDir` volume `cache` is mounted at `/tmp`.
