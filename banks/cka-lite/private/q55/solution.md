```bash
# 1. Inspect current CronJob schedule and concurrency policy
kubectl get cronjob {{.cj}} -n {{.namespace}} -o jsonpath='{.spec.schedule} / {.spec.concurrencyPolicy}{"\n"}'

# 2. Slow schedule to every 15 minutes and forbid overlapping runs
sed -i.bak   -e 's|\*/5 \* \* \* \*|*/15 * * * *|'   -e 's/concurrencyPolicy: Allow/concurrencyPolicy: Forbid/'   /opt/course/cka-q55-cronjob.yaml && rm -f /opt/course/cka-q55-cronjob.yaml.bak
kubectl apply -f /opt/course/cka-q55-cronjob.yaml

# 3. Verify updated CronJob
kubectl get cronjob {{.cj}} -n {{.namespace}} -o jsonpath='{.spec.schedule} / {.spec.concurrencyPolicy}{"\n"}'
```

**Root cause & fix:** `CronJob/{{.cj}}` ran every 5 minutes with `concurrencyPolicy: Allow`, letting slow runs overlap. Adjusting the schedule to `*/15 * * * *` and setting `Forbid` eliminates concurrent state collisions.
