# Failing HTTP Liveness Probe Alert

Monitoring flagged Pod **`{{.pod}}`** in namespace **`{{.namespace}}`** (manifest: **`/opt/course/ckad-q04-{{.pod}}.yaml`**) because its HTTP liveness probe is polling an unconfigured endpoint instead of the required health path.

## Acceptance Criteria
- Update Pod **`{{.pod}}`** so container `web` probes HTTP path **`{{.path}}`** on port `80` for `livenessProbe`.
- Remove the broken probe path (`/wrong-health-endpoint`) from both the manifest and the running Pod.
- Keep all resource requests, limits, and labels intact.
