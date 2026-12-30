**Where to look:** Check `Storage` task **Static HostPath PersistentVolume with Retain Policy**. Inspect live resource(s): `pv/{{.pv}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get pv {{.pv}} -o yaml`
---
**Fix strategy:** `PersistentVolume/{{.pv}}` used `Delete` reclaim policy and wrong capacity (`500Mi`). Recreating it with `Retain` and `{{.size}}` protects volume data.
