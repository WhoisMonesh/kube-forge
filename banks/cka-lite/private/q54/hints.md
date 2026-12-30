**Where to look:** Check `Workloads and Scheduling` task **Parallel Batch Job**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `job/{{.job}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get job {{.job}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `Job/{{.job}}` ran sequentially (`parallelism: 1`). Replacing the Job with `parallelism: 2` and `completions: {{.completions}}` enables parallel execution.
