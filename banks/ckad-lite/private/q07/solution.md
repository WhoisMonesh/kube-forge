```bash
# 1. Diagnose live cluster state
kubectl get cronjob {{.cron}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl patch cronjob {{.cron}} -n {{.namespace}} --type=merge -p '{"spec":{"schedule":"{{.schedule}}"}}'

# 3. Verify live outcome
kubectl get cronjob {{.cron}} -n {{.namespace}} -o jsonpath='{.spec.schedule}{"\n"}'
```

**Root cause & fix:** `CronJob/{{.cron}}` was parked on placeholder schedule `0 0 1 1 *`. Patching `spec.schedule` live to `{{.schedule}}` restores the expected cadence.
