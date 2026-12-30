**Where to look:** Check `Services and Networking` task **Headless Service for Stateful Discovery**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `svc/{{.svc}}`, `service/{{.svc}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get svc {{.svc}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `Service/{{.svc}}` allocated a virtual ClusterIP. Because `clusterIP` is immutable, recreating it with `clusterIP: None` turns it into a headless Service for stateful DNS discovery.
