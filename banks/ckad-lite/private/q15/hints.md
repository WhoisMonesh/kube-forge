**Where to look:** Check `Services and Networking` task **Headless Service for Stateful Discovery**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `svc/{{.svc}}`, `service/{{.svc}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get svc {{.svc}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `Service/{{.svc}}` allocated static ClusterIP `10.43.100.10`. Recreating it with `clusterIP: None` turns it into a headless Service for stateful DNS discovery.
