```bash
# 1. Diagnose live cluster state
kubectl describe resourcequota {{.quota}} -n {{.namespace}}

# 2. Fix live resource directly
kubectl patch resourcequota {{.quota}} -n {{.namespace}} --type=merge -p '{"spec":{"hard":{"pods":"{{.pods}}"}}}'

# 3. Verify live outcome
kubectl get resourcequota {{.quota}} -n {{.namespace}} -o jsonpath='{.spec.hard.pods}{"\n"}'
```

**Root cause & fix:** `ResourceQuota/{{.quota}}` allowed up to `100` pods, exceeding the tenant guardrails. Patching `spec.hard.pods` live to `"{{.pods}}"` enforces the approved ceiling.
