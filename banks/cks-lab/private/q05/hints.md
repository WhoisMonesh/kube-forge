**Where to look:** Check `Cluster Hardening` task **Least-Privilege RBAC Denying Secret Access**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `configmaps`, `secrets`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl describe role {{.role}} -n {{.namespace}}`
---
**Fix strategy:** `Role/{{.role}}` exposed `secrets` alongside `configmaps`. Removing `secrets` from the Role preserves config reads while blocking credential access.
