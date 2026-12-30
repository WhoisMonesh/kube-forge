**Where to look:** Check `Workloads and Scheduling` task **PriorityClass for Critical Workloads**. Inspect live resource(s): `priorityclass/{{.pc}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get priorityclass {{.pc}} -o yaml`
---
**Fix strategy:** `PriorityClass/{{.pc}}` carried value `500` (immutable in Kubernetes). Recreating it with value `{{.value}}` gives critical workloads proper scheduling priority.
