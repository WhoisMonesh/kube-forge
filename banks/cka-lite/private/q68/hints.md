**Where to look:** Check `Troubleshooting` task **Fix Scale-Out Blocked by Namespace Quota**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `resourcequota/team-quota`, `deployment/{{.app}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl describe replicaset -n {{.namespace}}`
---
**Fix strategy:** the namespace quota allowed 2 pods, so the ReplicaSet's create calls were rejected. Raising it to the approved limit lets the rest be created; scaling down and up again makes the controller retry at once instead of after its back-off delay.
