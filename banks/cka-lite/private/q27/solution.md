```bash
# 1. Diagnose live cluster state
kubectl get cronjob {{.cj}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl patch cronjob {{.cj}} -n {{.namespace}} --type=merge -p '{"spec":{"suspend":false}}'

# 3. Verify live outcome
kubectl get cronjob {{.cj}} -n {{.namespace}} -o jsonpath='{.spec.suspend}{"\n"}'
```

**Root cause & fix:** `CronJob/{{.cj}}` was left suspended (`suspend: true`), preventing scheduled runs. Patching `spec.suspend` to `false` resumes execution.
