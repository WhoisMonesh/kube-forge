**Where to look:** Check `Cluster Hardening` task **Create Immutable Security ConfigMap**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `configmap/{{.cm}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get configmap {{.cm}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `ConfigMap/{{.cm}}` remained mutable (`immutable: false`), allowing unauthorized runtime tampering. Setting `immutable: true` locks its contents.
