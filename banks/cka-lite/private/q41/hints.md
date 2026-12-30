**Where to look:** Check `Cluster Architecture, Installation and Configuration` task **Create Annotated Operations Namespace**. Inspect live resource(s): `namespace/{{.namespace}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get namespace {{.namespace}} -o yaml`
---
**Fix strategy:** `Namespace/{{.namespace}}` carried placeholder metadata (`owner=unknown`, `tier=sandbox`). Updating label `owner={{.owner}}` and annotation `tier=core` satisfies governance checks.
