```bash
# 1. Diagnose live cluster state
kubectl get cronjob {{.cj}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl patch cronjob {{.cj}} -n {{.namespace}} --type=merge -p '{"spec":{"concurrencyPolicy":"Forbid","schedule":"*/15 * * * *"}}'

# 3. Verify live outcome
kubectl get cronjob {{.cj}} -n {{.namespace}} -o jsonpath='{.spec.concurrencyPolicy} {.spec.schedule}{"\n"}'
```

**Root cause & fix:** `CronJob/{{.cj}}` allowed overlapping runs (`Allow`). Patching `concurrencyPolicy` to `Forbid` and schedule to `*/15 * * * *` prevents overlap.
