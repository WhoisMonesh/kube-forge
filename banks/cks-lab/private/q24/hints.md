**Where to look:** Check `Cluster Hardening` task **Namespace-Scoped pods/log Read Role**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `pods/log`, `pods`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl describe role {{.sa}}-role -n {{.namespace}}`
---
**Fix strategy:** `Role/{{.sa}}-role` granted `delete` on `pods` instead of read on `pods/log`. Narrowing the Role enforces least-privilege log reading.
