**Where to look:** Check `Cluster Architecture, Installation and Configuration` task **Deployment Viewer Role Across Namespaces**. Inspect live resource(s): `deployments.apps`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl describe clusterrole {{.sa}}-role`
---
**Fix strategy:** `ClusterRole/{{.sa}}-role` granted `delete` on `deployments`. Patching it to read-only `get`, `list`, `watch` satisfies least-privilege auditing.
