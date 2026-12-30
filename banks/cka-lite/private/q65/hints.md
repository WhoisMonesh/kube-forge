**Where to look:** Check `Storage` task **Mount PVC in Pod Container**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `pod/{{.pod}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get pod {{.pod}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `Pod/{{.pod}}` referenced `wrong-pvc` and mounted `/wrong-data`. Recreating it with `{{.pvc}}` mounted at `/data` restores persistent storage.
