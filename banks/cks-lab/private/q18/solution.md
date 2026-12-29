```bash
# 1. Diagnose live cluster state
kubectl get httproute {{.route}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl patch httproute {{.route}} -n {{.namespace}} --type=merge -p '{"spec":{"parentRefs":[{"name":"forge-gw","namespace":"{{.namespace}}"}],"rules":[{"matches":[{"path":{"type":"Exact","value":"/healthz"}}],"backendRefs":[{"name":"api-svc","port":8080}]}]}}'

# 3. Verify live outcome
kubectl get httproute {{.route}} -n {{.namespace}} -o jsonpath='{.spec.parentRefs[0].name} {.spec.rules[0].matches[0].path.value}{"\n"}'
```

**Root cause & fix:** `HTTPRoute/{{.route}}` exposed `/admin` via `debug-gw`. Patching `parentRefs` to `forge-gw` and path match to `/healthz` removes the privileged endpoint from ingress.
