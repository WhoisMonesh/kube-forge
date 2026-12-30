**Where to look:** Check `Workloads and Scheduling` task **RollingUpdate Strategy Tuning**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `deployment/{{.dep}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get deployment {{.dep}} -n {{.namespace}} -o jsonpath='{.spec.strategy}{"\n"}'`
---
**Fix strategy:** `Deployment/{{.dep}}` allowed `maxUnavailable: 1`, dipping below full capacity during updates. Patching `maxUnavailable` to `0` ensures full availability.
