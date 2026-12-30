**Where to look:** Check `Cluster Architecture, Installation and Configuration` task **ConfigMap Writer Role (No Delete)**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `configmaps`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl describe role {{.sa}}-role -n {{.namespace}}`
---
**Fix strategy:** `Role/{{.sa}}-role` allowed `delete` on `configmaps`. Patching it to remove `delete` keeps write capability without destructive deletion.
