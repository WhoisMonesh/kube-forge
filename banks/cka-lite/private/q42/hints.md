**Where to look:** Check `Services and Networking` task **Expose Deployment with ClusterIP Service**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `svc/{{.svc}}`, `{{.svc}}`, `service/{{.svc}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get svc {{.svc}} -n {{.namespace}} -o yaml`
`kubectl get endpoints {{.svc}} -n {{.namespace}}`
---
**Fix strategy:** `Service/{{.svc}}` selected `app: cip-wrong` instead of Deployment label `app: cip-app`. Patching the selector live restores endpoint population.
