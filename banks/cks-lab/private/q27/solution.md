```bash
# 1. Diagnose live cluster state
kubectl get configmap {{.cm}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl patch configmap {{.cm}} -n {{.namespace}} --type=merge -p '{"immutable":true}'

# 3. Verify live outcome
kubectl get configmap {{.cm}} -n {{.namespace}} -o jsonpath='{.immutable}{"\n"}'
```

**Root cause & fix:** `ConfigMap/{{.cm}}` remained mutable (`immutable: false`), allowing unauthorized runtime tampering. Setting `immutable: true` locks its contents.
