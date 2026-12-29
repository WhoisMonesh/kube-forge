```bash
# 1. Diagnose live cluster state
kubectl get httproute {{.route}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl patch httproute {{.route}} -n {{.namespace}} --type=merge -p '{"spec":{"parentRefs":[{"name":"forge-gw","namespace":"{{.namespace}}"}],"rules":[{"matches":[{"headers":[{"name":"x-env","value":"canary"}],"path":{"type":"PathPrefix","value":"/"}}],"backendRefs":[{"name":"canary-svc","port":80}]}]}}'

# 3. Verify live outcome
kubectl get httproute {{.route}} -n {{.namespace}} -o jsonpath='{.spec.parentRefs[0].name} {.spec.rules[0].matches[0].headers[0].name}{"\n"}'
```

**Root cause & fix:** `HTTPRoute/{{.route}}` was attached to `staging-gw` and lacked the `x-env` header match rule. Patching `parentRefs` and `headers` enables canary routing on `forge-gw`.
