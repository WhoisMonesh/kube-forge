### Audit Finding: RBAC-236 — Cluster Deployment Viewer Can Delete Deployments

The cross-namespace release dashboard uses `ServiceAccount/{{.sa}}` in `{{.namespace}}`. It only needs read-only access to `deployments.apps`, but its bound ClusterRole `{{.sa}}-role` currently allows deletion.

- **ServiceAccount:** `{{.namespace}}/{{.sa}}`
- **ClusterRole:** `{{.sa}}-role`
- **Staged manifest:** `/opt/course/cka-q36-dep-rbac.yaml`

**Acceptance criteria:**
- `{{.sa}}` is **allowed** to `list` `deployments.apps` cluster-wide.
- `{{.sa}}` is **denied** `delete` on `deployments.apps`.
