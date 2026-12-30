**Where to look:** Check `Cluster Setup` task **Restrict Gateway HTTPRoute to /healthz Only**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `{{.route}}`, `httproute/{{.route}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get httproute {{.route}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `HTTPRoute/{{.route}}` exposed `/admin` via `debug-gw`. Patching `parentRefs` to `forge-gw` and path match to `/healthz` removes the privileged endpoint from ingress.
