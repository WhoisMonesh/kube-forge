```bash
# 1. Diagnose live cluster state
kubectl describe resourcequota sec-quota -n {{.namespace}}

# 2. Fix live resource directly
kubectl patch resourcequota sec-quota -n {{.namespace}} --type=merge -p '{"spec":{"hard":{"pods":"10"}}}'

# 3. Verify live outcome
kubectl get resourcequota sec-quota -n {{.namespace}} -o jsonpath='{.spec.hard.pods}{"\n"}'
```

**Root cause & fix:** `ResourceQuota/sec-quota` allowed `200` pods, leaving the namespace vulnerable to DoS exhaustion. Patching `spec.hard.pods` to `"10"` enforces hard containment.
