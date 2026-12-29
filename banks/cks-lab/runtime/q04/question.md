### Security Finding: SEC-104 — Container Runs Writable with Excess Capabilities

`Pod/{{.pod}}` in namespace `{{.namespace}}` permits privilege escalation, leaves the root filesystem writable, and drops only a single Linux capability.

- **Namespace:** `{{.namespace}}`
- **Pod:** `{{.pod}}`

**Acceptance criteria:**
- Container `app` sets `readOnlyRootFilesystem: true`, `allowPrivilegeEscalation: false`, and drops `ALL` capabilities.
- Recreate `Pod/{{.pod}}` cleanly from the live cluster resource.
