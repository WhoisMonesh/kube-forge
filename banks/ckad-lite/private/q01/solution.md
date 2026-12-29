```bash
# 1. Diagnose live cluster state
kubectl get configmap {{.configmap}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl patch configmap {{.configmap}} -n {{.namespace}} --type=merge -p '{"data":{"{{.envKey}}":"{{.envVal}}"}}'

# 3. Verify live outcome
kubectl get configmap {{.configmap}} -n {{.namespace}} -o jsonpath='{.data.{{.envKey}}}{"\n"}'
```

**Root cause & fix:** `ConfigMap/{{.configmap}}` held legacy value `debug-legacy` for `{{.envKey}}`. Patching the key live to `{{.envVal}}` keeps sibling keys intact while fixing configuration.
