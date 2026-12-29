```bash
# 1. Diagnose live cluster state
kubectl get serviceaccount {{.sa}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl patch serviceaccount {{.sa}} -n {{.namespace}} --type=merge -p '{"imagePullSecrets":[{"name":"{{.secret}}"}]}'

# 3. Verify live outcome
kubectl get serviceaccount {{.sa}} -n {{.namespace}} -o jsonpath='{.imagePullSecrets[0].name}{"\n"}'
```

**Root cause & fix:** `ServiceAccount/{{.sa}}` referenced retired pull secret `stale-regcred`. Patching `imagePullSecrets` to `{{.secret}}` restores authenticated registry pulls.
