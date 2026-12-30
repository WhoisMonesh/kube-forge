**Where to look:** Check `Cluster Architecture, Installation and Configuration` task **Label Namespace with Environment Metadata**. Inspect live resource(s): `namespace/{{.namespace}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get namespace {{.namespace}} --show-labels`
---
**Fix strategy:** `Namespace/{{.namespace}}` carried placeholder label `env=unassigned`. Relabeling it live to `env={{.env}}` fixes selector targeting and billing attribution.
