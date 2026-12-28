### Critical Finding: RBAC-119 — ServiceAccount Bound to `cluster-admin`

A privilege escalation review discovered that `ServiceAccount/{{.sa}}` in namespace `{{.namespace}}` holds cluster-wide `cluster-admin` access via `ClusterRoleBinding/{{.sa}}-admin-bind`.

- **Namespace / SA:** `{{.namespace}}` / `{{.sa}}`
- **Excessive binding:** `ClusterRoleBinding/{{.sa}}-admin-bind`

**Acceptance criteria:**
- Delete `ClusterRoleBinding/{{.sa}}-admin-bind` so `{{.sa}}` can no longer `delete` `secrets`.
