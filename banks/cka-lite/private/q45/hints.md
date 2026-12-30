**Where to look:** Check `Services and Networking` task **Create ExternalName Service Alias**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `svc/{{.svc}}`, `service/{{.svc}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get svc {{.svc}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `Service/{{.svc}}` pointed to retired host `legacy.invalid.example`. Patching `externalName` to `{{.target}}` restores DNS aliasing.
