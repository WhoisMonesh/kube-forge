**Where to look:** Check `Workloads and Scheduling` task **HorizontalPodAutoscaler Configuration**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `hpa/{{.deploy}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl describe hpa {{.deploy}} -n {{.namespace}}`
---
**Fix strategy:** `HorizontalPodAutoscaler/{{.deploy}}` capped scaling at `maxReplicas: 2` and targeted `95%` CPU. Patching it live to `maxReplicas: {{.maxRep}}` and `{{.cpuPct}}%` CPU restores responsive autoscaling.
