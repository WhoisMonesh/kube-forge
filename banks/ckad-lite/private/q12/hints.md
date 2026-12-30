**Where to look:** Check `Application Deployment` task **Zero-Downtime Deployment Rollout Tuning**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `deployment/{{.deploy}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get deployment {{.deploy}} -n {{.namespace}} -o jsonpath='{.spec.strategy}{"\n"}'`
---
**Fix strategy:** `Deployment/{{.deploy}}` allowed `maxUnavailable: 100%`, causing complete outages on rollout. Patching `maxUnavailable` to `0` enforces zero-downtime updates.
