**Where to look:** Check `Storage` task **Create and Mount ConfigMap Volume**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `configmap/{{.cm}}`, `pod/{{.pod}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get pod {{.pod}} -n {{.namespace}} -o yaml`
`kubectl get configmap {{.cm}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `ConfigMap/{{.cm}}` had drifted `greeting: goodbye` and `Pod/{{.pod}}` mounted it at `/etc/wrong-cfg`. Updating both restores `/etc/cfg` mounting and expected content.
