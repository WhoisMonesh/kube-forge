**Where to look:** Check `Services and Networking` task **Gateway API HTTPRoute Request Header Match**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `{{.route}}`, `httproute/{{.route}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get httproute {{.route}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `HTTPRoute/{{.route}}` was attached to `staging-gw` and lacked the `x-env` header match rule. Patching `parentRefs` and `headers` enables canary routing on `forge-gw`.
