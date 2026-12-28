# Release Rollout Policy Misconfiguration

Deployment **`{{.deploy}}`** in namespace **`{{.namespace}}`** (manifest: **`/opt/course/ckad-q12-{{.deploy}}.yaml`**) currently uses an overly aggressive `maxUnavailable: 100%` rolling update setting, violating availability targets during releases.

## Acceptance Criteria
- Update Deployment **`{{.deploy}}`** so `spec.strategy.rollingUpdate.maxUnavailable` is set to **`{{.maxUnavail}}`**.
- Keep `spec.strategy.type: RollingUpdate`, `maxSurge: 1`, `replicas: 2`, and container configuration intact.
