**Where to look:** Check `Troubleshooting` task **Fix Pending Pod with Bad nodeSelector**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `pod/{{.pod}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl describe pod {{.pod}} -n {{.namespace}}`
---
**Fix strategy:** `Pod/{{.pod}}` stayed `Pending` due to an unschedulable `nodeSelector` (`nonexistent-tpu-v9`). Replacing it with `kubernetes.io/os: linux` lets the scheduler place the pod immediately.
