**Where to look:** Check `Services and Networking` task **Service with ClientIP SessionAffinity**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `svc/{{.svc}}`, `service/{{.svc}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get svc {{.svc}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `Service/{{.svc}}` used `sessionAffinity: None`, scattering stateful client sessions across backends. Patching it to `ClientIP` restores sticky routing.
