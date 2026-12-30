**Where to look:** Check `Services and Networking` task **Expose Service via Gateway API HTTPRoute**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `{{.routeName}}`, `httproute/{{.routeName}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get httproute {{.routeName}} -n {{.namespace}} -o yaml`
`kubectl get svc {{.service}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `HTTPRoute/{{.routeName}}` had two faults: it attached to retired Gateway `legacy-gw` and forwarded traffic to nonexistent backend `wrong-backend:9999`. Patching `parentRefs` to `forge-gw` and `backendRefs` to `{{.service}}:{{.port}}` restores end-to-end routing.
