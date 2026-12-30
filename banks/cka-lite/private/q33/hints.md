**Where to look:** Check `Cluster Architecture, Installation and Configuration` task **Create Namespace LimitRange**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `limitrange/default-limits`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get limitrange default-limits -n {{.namespace}} -o yaml`
---
**Fix strategy:** `LimitRange/default-limits` defaulted containers to `2Gi` memory. Patching `default.memory` to `{{.mem}}` right-sizes namespace defaults.
