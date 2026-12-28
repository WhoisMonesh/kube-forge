# Security Finding: Unnecessary API Token Mounting

An application security review in namespace **`{{.namespace}}`** flagged ServiceAccount **`{{.sa}}`** (manifest: **`/opt/course/ckad-q10-{{.sa}}.yaml`**) because it automatically mounts Kubernetes API tokens into pods that do not call the API server.

## Acceptance Criteria
- Disable automatic API token mounting on ServiceAccount **`{{.sa}}`** in namespace **`{{.namespace}}`**.
- Keep the ServiceAccount metadata and labels intact.
