### Audit Ticket: RBAC-122 — Export Live ClusterRoleBinding Inventory

SOC requested a fresh inventory of all ClusterRoleBindings (to spot `cluster-admin` grants) written to `/opt/course/kf-rbac-{{.tag}}.txt`.

- **Output file:** `/opt/course/kf-rbac-{{.tag}}.txt`

**Acceptance criteria:**
- Overwrite `/opt/course/kf-rbac-{{.tag}}.txt` with live `kubectl get clusterrolebindings -o wide` output containing `cluster-admin`.
