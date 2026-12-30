**Where to look:** Check `Application Design and Build` task **Scheduled CronJob**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `cronjob/{{.cron}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get cronjob {{.cron}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `CronJob/{{.cron}}` was parked on placeholder schedule `0 0 1 1 *`. Patching `spec.schedule` live to `{{.schedule}}` restores the expected cadence.
