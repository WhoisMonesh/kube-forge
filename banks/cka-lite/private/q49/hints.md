**Where to look:** Check `Services and Networking` task **Gateway API HTTPRoute with Path Prefix**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `{{.route}}`, `httproute/{{.route}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get httproute {{.route}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `HTTPRoute/{{.route}}` pointed to `old-gw` and `/deprecated`. Patching `parentRefs` to `forge-gw` and path to `{{.path}}` restores routing.
