**Where to look:** Check `Workloads and Scheduling` task **Scale Workload Deployment**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `deployment/{{.app}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get deployment {{.app}} -n {{.namespace}} -o wide`
---
**Fix strategy:** `Deployment/{{.app}}` was under-scaled at 1 replica during peak demand. Scaling it live to `{{.replicas}}` restores required capacity.
