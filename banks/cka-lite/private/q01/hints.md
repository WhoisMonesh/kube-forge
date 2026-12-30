**Where to look:** Check `Cluster Architecture, Installation and Configuration` task **Scoped CI ServiceAccount RBAC**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `namespace/{{.namespace}}`, `serviceaccount/{{.sa}}`, `pods`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl describe role {{.role}} -n {{.namespace}}`
`kubectl auth can-i delete pods -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true`
---
**Fix strategy:** `Role/{{.role}}` allowed destructive `delete` on `pods` and lacked `get` on `pods/log`. Patching the live Role rules to `pods` (`get`, `list`, `watch`) and `pods/log` (`get`) enforces least-privilege CI inspection while blocking deletion and Secret access.
