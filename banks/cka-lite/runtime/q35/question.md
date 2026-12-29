### Security Finding: SEC-235 — Unnecessary API Token Mounted on ServiceAccount

Workloads using `ServiceAccount/{{.sa}}` in namespace `{{.namespace}}` do not communicate with the Kubernetes API server, yet the ServiceAccount currently auto-mounts API bearer tokens into every pod.

- **Namespace:** `{{.namespace}}`
- **ServiceAccount:** `{{.sa}}`

**Acceptance criteria:**
- `ServiceAccount/{{.sa}}` sets `automountServiceAccountToken: false`.
