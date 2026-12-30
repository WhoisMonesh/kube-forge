```bash
# 1. Diagnose live cluster state
kubectl get secret {{.secret}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly (preserve APP_ENV, add required key, remove LEGACY_TOKEN)
kubectl patch secret {{.secret}} -n {{.namespace}} --type=merge -p '{"stringData":{"{{.key}}":"s3cr3t-lab-value"},"data":{"LEGACY_TOKEN":null}}'

# 3. Verify live outcome
kubectl get secret {{.secret}} -n {{.namespace}} -o jsonpath='{.data.{{.key}}}{"\n"}'
```

**Root cause & fix:** `Secret/{{.secret}}` still carried the retired `LEGACY_TOKEN` entry. Recreating it live with `{{.key}}` removes the stale token and stores the base64-encoded credential.
