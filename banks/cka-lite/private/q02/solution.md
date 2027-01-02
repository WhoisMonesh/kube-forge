```bash
# 1. Inspect the live HTTPRoute and target Service
kubectl get httproute {{.routeName}} -n {{.namespace}} -o yaml
kubectl get svc {{.service}} -n {{.namespace}} -o yaml

# 2. Patch both parentRefs and backendRefs live
kubectl patch httproute {{.routeName}} -n {{.namespace}} --type=merge -p '{"spec":{"parentRefs":[{"name":"forge-gw","namespace":"{{.namespace}}"}],"rules":[{"matches":[{"path":{"type":"PathPrefix","value":"/"}}],"backendRefs":[{"name":"{{.service}}","port":{{.port}}}]}]}}'

# 3. Verify updated route attachment and backend target
kubectl get httproute {{.routeName}} -n {{.namespace}} -o jsonpath='{.spec.parentRefs[0].name} -> {.spec.rules[0].backendRefs[0].name}:{.spec.rules[0].backendRefs[0].port}{"\n"}'
```

**Root cause & fix:** `HTTPRoute/{{.routeName}}` had two faults: it attached to retired Gateway `legacy-gw` and forwarded traffic to nonexistent backend `wrong-backend:9999`. Patching `parentRefs` to `forge-gw` and `backendRefs` to `{{.service}}:{{.port}}` restores end-to-end routing.
