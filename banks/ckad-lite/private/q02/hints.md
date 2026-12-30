**Where to look:** Check `Services and Networking` task **Publish App with Gateway HTTPRoute**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `{{.routeName}}`, `httproute/{{.routeName}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get httproute {{.routeName}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `HTTPRoute/{{.routeName}}` pointed at `legacy-gw`. Patching `parentRefs` to `forge-gw` attaches the route and serves `{{.service}}:80`.
