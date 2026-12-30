**Where to look:** Check `Troubleshooting` task **Fix Missing ConfigMap Referenced by Deployment**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `configmap/{{.cm}}`, `deployment/api-deploy`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get configmap {{.cm}} -n {{.namespace}} -o yaml`
`kubectl get deployment api-deploy -n {{.namespace}} -o jsonpath='{.spec.template.spec.containers[0].env[0]}{"`
---
**Fix strategy:** Dual configuration fault: `ConfigMap/{{.cm}}` drifted to `APP_MODE: staging`, and `Deployment/api-deploy` referenced nonexistent `{{.cm}}-stale`. Patching both objects live restores production config and brings the Deployment ready.
