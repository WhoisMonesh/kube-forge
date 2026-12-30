**Where to look:** Check `Cluster Architecture, Installation and Configuration` task **Cap Services & Secrets via Object Count Quota**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `resourcequota/obj-quota`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl describe resourcequota obj-quota -n {{.namespace}}`
---
**Fix strategy:** `ResourceQuota/obj-quota` permitted overly loose object counts (`services: "50"`). Patching `services` to `{{.maxSvc}}` and `secrets` to `5` tightens namespace limits.
