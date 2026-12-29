```bash
# 1. Diagnose live cluster state
kubectl get httproute {{.routeName}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl patch httproute {{.routeName}} -n {{.namespace}} --type=merge -p '{"spec":{"parentRefs":[{"name":"forge-gw","namespace":"{{.namespace}}"}],"rules":[{"matches":[{"path":{"type":"PathPrefix","value":"/"}}],"backendRefs":[{"name":"{{.service}}","port":80}]}]}}'

# 3. Verify live outcome
kubectl get httproute {{.routeName}} -n {{.namespace}} -o jsonpath='{.spec.parentRefs[0].name} -> {.spec.rules[0].backendRefs[0].name}:{.spec.rules[0].backendRefs[0].port}{"\n"}'
```

**Root cause & fix:** `HTTPRoute/{{.routeName}}` pointed at `legacy-gw`. Patching `parentRefs` to `forge-gw` attaches the route and serves `{{.service}}:80`.
