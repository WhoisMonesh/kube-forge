```bash
# 1. Diagnose live cluster state
kubectl get serviceaccount {{.sa}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl patch serviceaccount {{.sa}} -n {{.namespace}} --type=merge -p '{"automountServiceAccountToken":false}'

# 3. Verify live outcome
kubectl get serviceaccount {{.sa}} -n {{.namespace}} -o jsonpath='{.automountServiceAccountToken}{"\n"}'
```

**Root cause & fix:** `ServiceAccount/{{.sa}}` automounted cluster tokens unnecessarily. Patching `automountServiceAccountToken` to `false` reduces credential exposure.
