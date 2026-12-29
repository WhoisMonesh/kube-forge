Check `spec.schedule` via `kubectl -n {{.namespace}} get cronjob {{.cron}}`.
---
Update only the `schedule:` line in the live cluster resource and re-apply.
