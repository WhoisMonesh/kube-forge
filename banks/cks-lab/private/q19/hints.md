**Where to look:** Check `Cluster Hardening` task **Remove Over-Permissive cluster-admin Binding**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `secrets`, `clusterrolebinding/{{.sa}}-admin-bind`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl describe clusterrolebinding {{.sa}}-admin-bind`
`kubectl auth can-i '*' secrets --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true`
---
**Fix strategy:** `ClusterRoleBinding/{{.sa}}-admin-bind` granted full `cluster-admin` privileges to a workload ServiceAccount. Deleting the binding immediately revokes cluster-wide access.
