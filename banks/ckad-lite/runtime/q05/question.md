# Premature Traffic Routing During Pod Startup

Pod **`{{.pod}}`** in namespace **`{{.namespace}}`** (manifest: **`/opt/course/ckad-q05-{{.pod}}.yaml`**) is receiving load-balancer traffic before its application warms up because its readiness probe starts immediately with no grace delay.

## Acceptance Criteria
- Configure `readinessProbe.initialDelaySeconds` on Pod **`{{.pod}}`** to **`{{.delay}}`**.
- Keep the existing HTTP readiness probe path `/`, port `80`, and container resources intact.
