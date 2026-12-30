**Where to look:** Check `Troubleshooting` task **Fix Suspended CronJob**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `cronjob/{{.cj}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get cronjob {{.cj}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `CronJob/{{.cj}}` was left suspended (`suspend: true`), preventing scheduled runs. Patching `spec.suspend` to `false` resumes execution.
