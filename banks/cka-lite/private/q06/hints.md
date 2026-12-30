**Where to look:** Check `Storage` task **Dynamic PersistentVolumeClaim**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `pvc/{{.pvc}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get pvc {{.pvc}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `PersistentVolumeClaim/{{.pvc}}` was sized at `256Mi`, below workload demand. Expanding its storage request live to `{{.size}}` resolves the capacity shortfall.
