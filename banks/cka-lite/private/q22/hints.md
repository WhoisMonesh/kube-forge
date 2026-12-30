**Where to look:** Check `Troubleshooting` task **Raise Deployment Memory Limit**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `deployment/{{.dep}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get deployment {{.dep}} -n {{.namespace}} -o jsonpath='{.spec.template.spec.containers[0].resources}{"\n"}'`
---
**Fix strategy:** `Deployment/{{.dep}}` suffered OOM kills under a `32Mi` memory limit. Raising `limits.memory` to `128Mi` on the live Deployment stabilizes the workload.
