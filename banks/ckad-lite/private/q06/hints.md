**Where to look:** Check `Application Design and Build` task **Batch Job with Completions**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `job/{{.job}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get job {{.job}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `Job/{{.job}}` was configured with `completions: 1`. Because Job completion counts are immutable, replacing the Job with `completions: {{.completions}}` executes all required batch runs.
