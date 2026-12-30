**Where to look:** Check `Storage` task **Create Pod with Bounded emptyDir Volume**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `pod/{{.pod}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get pod {{.pod}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `Pod/{{.pod}}` set an unbounded `10Gi` emptyDir `sizeLimit`. Replacing it with `64Mi` caps ephemeral disk consumption.
