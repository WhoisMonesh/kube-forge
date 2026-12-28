Check `spec.schedule` via `kubectl -n {{.namespace}} get cronjob {{.cron}}`.
---
Update only the `schedule:` line in `/opt/course/ckad-q07-{{.cron}}.yaml` and re-apply.
