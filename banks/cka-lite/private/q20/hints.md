**Where to look:** Check `Troubleshooting` task **Fix Service TargetPort Mapping**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `svc/{{.svc}}`, `service/{{.svc}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get svc {{.svc}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `Service/{{.svc}}` forwarded traffic to dead port `9999` instead of container port `8080`. Patching `targetPort` to `8080` restores connectivity.
