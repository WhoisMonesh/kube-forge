**Where to look:** Check `Cluster Hardening` task **Least-Privilege ConfigMap Reader SA**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `configmaps`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl describe role {{.sa}}-role -n {{.namespace}}`
---
**Fix strategy:** `Role/{{.sa}}-role` granted `delete` on `configmaps`. Narrowing verbs to `get`, `list` enforces least privilege.
