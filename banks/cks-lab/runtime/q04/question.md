### Security Finding: SEC-104 — Container Runs Writable with Excess Capabilities

`Pod/{{.pod}}` in namespace `{{.namespace}}` permits privilege escalation, leaves the root filesystem writable, and drops only a single Linux capability.

- **Namespace:** `{{.namespace}}`
- **Pod:** `{{.pod}}`
- **Staged manifest:** `/opt/course/cks-q04-caps-ro.yaml`

**Acceptance criteria:**
- Container `app` sets `readOnlyRootFilesystem: true`, `allowPrivilegeEscalation: false`, and drops `ALL` capabilities.
- Recreate `Pod/{{.pod}}` cleanly from `/opt/course/cks-q04-caps-ro.yaml`.
