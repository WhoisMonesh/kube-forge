**Where to look:** Check `Cluster Architecture, Installation and Configuration` task **Read-Only Secrets ServiceAccount**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `secrets`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl describe role {{.sa}}-role -n {{.namespace}}`
---
**Fix strategy:** `Role/{{.sa}}-role` granted excessive verbs on `secrets`. Patching its verbs to `["get"]` enforces read-only Secret access.
