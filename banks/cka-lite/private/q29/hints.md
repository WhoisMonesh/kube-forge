**Where to look:** Check `Cluster Architecture, Installation and Configuration` task **ClusterRole for PersistentVolume & StorageClass Inspection**. Inspect live resource(s): `persistentvolumes`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl describe clusterrole {{.sa}}-role`
---
**Fix strategy:** `ClusterRole/{{.sa}}-role` granted `delete` on `persistentvolumes`. Patching it to read-only `get`, `list`, `watch` enforces least-privilege storage auditing.
