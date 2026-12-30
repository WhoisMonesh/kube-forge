**Where to look:** Check `Workloads and Scheduling` task **Deployment with IfNotPresent Pull Policy**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `deployment/{{.dep}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get deployment {{.dep}} -n {{.namespace}} -o jsonpath='{.spec.template.spec.containers[0].imagePullPolicy}{"\n"}'`
---
**Fix strategy:** `Deployment/{{.dep}}` used `imagePullPolicy: Always`, causing unnecessary registry pulls and rate-limit failures. Patching to `IfNotPresent` stabilizes rollouts.
