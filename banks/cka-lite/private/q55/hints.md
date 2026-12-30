**Where to look:** Check `Workloads and Scheduling` task **CronJob with Forbid Concurrency**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `cronjob/{{.cj}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get cronjob {{.cj}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `CronJob/{{.cj}}` allowed overlapping runs (`Allow`). Patching `concurrencyPolicy` to `Forbid` and schedule to `*/15 * * * *` prevents overlap.
