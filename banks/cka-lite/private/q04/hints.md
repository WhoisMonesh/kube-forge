**Where to look:** Check `Cluster Architecture, Installation and Configuration` task **Create ClusterRole for Node Inspection**. Inspect live resource(s): `clusterrole/{{.crole}}`, `nodes`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl describe clusterrole {{.crole}}`
`kubectl auth can-i list nodes --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true`
---
**Fix strategy:** `ClusterRole/{{.crole}}` granted access to `namespaces` instead of `nodes`. Patching the ClusterRole rules to read-only `nodes` verbs enables node inspection while blocking deletion.
