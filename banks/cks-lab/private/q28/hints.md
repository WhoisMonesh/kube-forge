**Where to look:** Check `Cluster Hardening` task **Endpoints Read-Only Role**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `endpoints`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl describe role {{.sa}}-role -n {{.namespace}}`
---
**Fix strategy:** `Role/{{.sa}}-role` granted `delete` on `endpoints`. Patching verbs to `get`, `list` removes disruption risk.
