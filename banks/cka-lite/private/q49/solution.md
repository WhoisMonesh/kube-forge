```bash
# 1. Diagnose live cluster state
kubectl get httproute {{.route}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl patch httproute {{.route}} -n {{.namespace}} --type=merge -p '{"spec":{"parentRefs":[{"name":"forge-gw","namespace":"{{.namespace}}"}],"rules":[{"matches":[{"path":{"type":"PathPrefix","value":"{{.path}}"}}],"backendRefs":[{"name":"web-svc","port":80}]}]}}'

# 3. Verify live outcome
kubectl get httproute {{.route}} -n {{.namespace}} -o jsonpath='{.spec.parentRefs[0].name} {.spec.rules[0].matches[0].path.value}{"\n"}'
```

**Root cause & fix:** `HTTPRoute/{{.route}}` pointed to `old-gw` and `/deprecated`. Patching `parentRefs` to `forge-gw` and path to `{{.path}}` restores routing.
