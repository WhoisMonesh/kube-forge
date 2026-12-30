**Where to look:** Check `Troubleshooting` task **Restore Zeroed-Out Deployment Replicas**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `deployment/{{.dep}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get deployment {{.dep}} -n {{.namespace}}`
---
**Fix strategy:** `Deployment/{{.dep}}` was accidentally scaled to `0` replicas. Scaling it live back to `{{.replicas}}` restores service availability.
