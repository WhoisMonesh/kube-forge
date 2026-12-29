### Change Ticket: CFG-262 — ConfigMap Content and Mount Path Drift

`Pod/{{.pod}}` in namespace `{{.namespace}}` cannot find its greeting configuration because `ConfigMap/{{.cm}}` carries a stale message and the volume is mounted at the wrong directory.

- **Namespace:** `{{.namespace}}`
- **ConfigMap:** `{{.cm}}` (required `greeting: hello`)
- **Pod:** `{{.pod}}` (required `mountPath: /etc/cfg`)

**Acceptance criteria:**
- `ConfigMap/{{.cm}}` sets `greeting: hello`.
- `Pod/{{.pod}}` mounts the ConfigMap volume at `/etc/cfg`.
