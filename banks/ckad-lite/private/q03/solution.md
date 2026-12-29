```bash
# 1. Diagnose live cluster state
kubectl get secret {{.secret}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl create secret generic {{.secret}} -n {{.namespace}} --from-literal={{.key}}={{.val}} --dry-run=client -o yaml | kubectl apply -f -

# 3. Verify live outcome
kubectl get secret {{.secret}} -n {{.namespace}} -o jsonpath='{.data.{{.key}}}{"\n"}'
```

**Root cause & fix:** `Secret/{{.secret}}` still carried the retired `LEGACY_TOKEN` entry. Recreating it live with `{{.key}}` removes the stale token and stores the base64-encoded credential.
