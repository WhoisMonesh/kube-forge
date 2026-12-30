**Where to look:** Check `Troubleshooting` task **Fix Deployment RollingUpdate Surge Mismatch**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `deployment/{{.dep}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get deployment {{.dep}} -n {{.namespace}} -o jsonpath='{.spec.strategy}{"\n"}'`
---
**Fix strategy:** `Deployment/{{.dep}}` used `strategy.type: Recreate`, causing full downtime during rollouts. Patching to `RollingUpdate` with `maxSurge: 1` and `maxUnavailable: 0` guarantees zero-downtime updates.
