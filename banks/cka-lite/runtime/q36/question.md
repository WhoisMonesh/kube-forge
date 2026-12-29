### Audit Finding: RBAC-236 — Cluster Deployment Viewer Can Delete Deployments

The cross-namespace release dashboard uses `ServiceAccount/{{.sa}}` in `{{.namespace}}`. It only needs read-only access to `deployments.apps`, but its bound ClusterRole `{{.sa}}-role` currently allows deletion.

- **ServiceAccount:** `{{.namespace}}/{{.sa}}`
- **ClusterRole:** `{{.sa}}-role`

**Acceptance criteria:**
- `{{.sa}}` is **allowed** to `list` `deployments.apps` cluster-wide.
- `{{.sa}}` is **denied** `delete` on `deployments.apps`.
