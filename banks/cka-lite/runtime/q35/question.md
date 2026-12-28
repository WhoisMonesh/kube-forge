### Security Finding: SEC-235 — Unnecessary API Token Mounted on ServiceAccount

Workloads using `ServiceAccount/{{.sa}}` in namespace `{{.namespace}}` do not communicate with the Kubernetes API server, yet the ServiceAccount currently auto-mounts API bearer tokens into every pod.

- **Namespace:** `{{.namespace}}`
- **ServiceAccount:** `{{.sa}}`
- **Staged manifest:** `/opt/course/cka-q35-sa.yaml`

**Acceptance criteria:**
- `ServiceAccount/{{.sa}}` sets `automountServiceAccountToken: false`.
- Staged manifest retains full YAML with `automountServiceAccountToken: true` removed.
