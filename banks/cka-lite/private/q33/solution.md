```bash
# 1. Diagnose live cluster state
kubectl get limitrange default-limits -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl patch limitrange default-limits -n {{.namespace}} --type=merge -p '{"spec":{"limits":[{"type":"Container","default":{"memory":"{{.mem}}"},"defaultRequest":{"memory":"64Mi"}}]}}'

# 3. Verify live outcome
kubectl get limitrange default-limits -n {{.namespace}} -o jsonpath='{.spec.limits[0].default.memory}{"\n"}'
```

**Root cause & fix:** `LimitRange/default-limits` defaulted containers to `2Gi` memory. Patching `default.memory` to `{{.mem}}` right-sizes namespace defaults.
