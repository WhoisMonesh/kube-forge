**Where to look:** Check `Services and Networking` task **Service with Named TargetPort**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `service/{{.svc}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get svc {{.svc}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `Service/{{.svc}}` exposed port `9090` forwarding to numeric port `8081` instead of the named container port `http`. Patching the Service port mapping restores backend routing.
