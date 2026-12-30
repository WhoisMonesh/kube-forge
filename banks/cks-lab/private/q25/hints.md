**Where to look:** Check `Cluster Hardening` task **Revoke pods/exec Access from Support SA**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `pods/exec`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl describe role {{.sa}}-role -n {{.namespace}}`
---
**Fix strategy:** `Role/{{.sa}}-role` allowed `pods/exec`. Removing that subresource revokes interactive shell access.
