**Where to look:** Check `Cluster Hardening` task **Strip Delete Secrets Permission from CI SA**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `secrets`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl describe role {{.sa}}-role -n {{.namespace}}`
---
**Fix strategy:** `Role/{{.sa}}-role` granted `delete` on `secrets`. Patching it to `["get"]` eliminates destructive credential permissions.
