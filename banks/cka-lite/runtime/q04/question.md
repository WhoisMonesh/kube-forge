### Incident Ticket: OBS-118 — Node Exporter ServiceAccount Missing Cluster Permissions

The node inspection agent running as ServiceAccount `{{.sa}}` in namespace `{{.namespace}}` is logging `Forbidden` errors when trying to list cluster `nodes`. Its ClusterRole `{{.crole}}` was accidentally scoped to the wrong core resource.

- **ServiceAccount:** `{{.namespace}}/{{.sa}}`
- **ClusterRole / Binding:** `{{.crole}}` / `{{.crole}}-binding`
- **Staged manifest:** `/opt/course/cka-q04-node-rbac.yaml`

**Acceptance criteria:**
- `ClusterRole/{{.crole}}` exists and grants read-only access (`get`, `list`, `watch`) on `nodes`.
- `system:serviceaccount:{{.namespace}}:{{.sa}}` is **allowed** to `list` `nodes` and **denied** `delete` on `nodes`.
