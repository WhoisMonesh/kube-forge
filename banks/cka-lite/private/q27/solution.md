```bash
# 1. Inspect CronJob suspend status
kubectl get cronjob {{.cj}} -n {{.namespace}}

# 2. Unsuspend the CronJob in place and re-apply
sed -i.bak 's/suspend: true/suspend: false/' /opt/course/cka-q27-cronjob.yaml && rm -f /opt/course/cka-q27-cronjob.yaml.bak
kubectl apply -f /opt/course/cka-q27-cronjob.yaml

# 3. Verify CronJob is active
kubectl get cronjob {{.cj}} -n {{.namespace}} -o jsonpath='{.spec.suspend}{"\n"}'
```

**Root cause & fix:** `CronJob/{{.cj}}` remained paused (`suspend: true`) after maintenance. Flipping `suspend` to `false` in `/opt/course/cka-q27-cronjob.yaml` and re-applying restores the scheduled job execution.
