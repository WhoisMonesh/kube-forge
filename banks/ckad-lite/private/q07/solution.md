### 1. Diagnose / inspect
```bash
kubectl -n {{.namespace}} get cronjob {{.cron}} -o yaml
```

### 2. Apply surgical fix
```bash
sed -i.bak 's|schedule: "0 0 1 1 \*"|schedule: "{{.schedule}}"|' /opt/course/ckad-q07-{{.cron}}.yaml && rm -f /opt/course/ckad-q07-{{.cron}}.yaml.bak
kubectl apply -f /opt/course/ckad-q07-{{.cron}}.yaml
```

### 3. Verify
```bash
kubectl -n {{.namespace}} get cronjob {{.cron}} -o jsonpath='{.spec.schedule}'
```

**Root cause & fix:** CronJob `{{.cron}}` was pinned to the stale yearly schedule `0 0 1 1 *`. Updating `spec.schedule` in place to `{{.schedule}}` and re-applying aligns the job cadence with operations policy.
