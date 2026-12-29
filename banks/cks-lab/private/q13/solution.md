```bash
# 1. Diagnose live cluster state
kubectl describe resourcequota secrets-cap -n {{.namespace}}

# 2. Fix live resource directly
kubectl patch resourcequota secrets-cap -n {{.namespace}} --type=merge -p '{"spec":{"hard":{"secrets":"5"}}}'

# 3. Verify live outcome
kubectl get resourcequota secrets-cap -n {{.namespace}} -o jsonpath='{.spec.hard.secrets}{"\n"}'
```

**Root cause & fix:** `ResourceQuota/secrets-cap` allowed `100` Secrets. Patching `spec.hard.secrets` to `"5"` restricts secret sprawl.
