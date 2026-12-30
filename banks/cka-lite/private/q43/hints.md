**Where to look:** Check `Services and Networking` task **Create NodePort Service**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `svc/{{.svc}}`, `service/{{.svc}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get svc {{.svc}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `Service/{{.svc}}` remained `ClusterIP`. Patching `spec.type` to `NodePort` exposes it on cluster nodes.
