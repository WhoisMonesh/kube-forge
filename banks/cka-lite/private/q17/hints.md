**Where to look:** Check `Troubleshooting` task **Fix Service Selector Mismatch**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `{{.svc}}`, `service/{{.svc}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get svc {{.svc}} -n {{.namespace}} -o yaml`
`kubectl get endpoints {{.svc}} -n {{.namespace}}`
---
**Fix strategy:** Dual Service fault: `Service/{{.svc}}` selected `app: api-typo` instead of `app: api-app` (leaving zero endpoints) and forwarded to `targetPort: 80` while `nginx` listens on `8080`. Fixing both fields restores live routing.
