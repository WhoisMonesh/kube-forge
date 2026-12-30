**Where to look:** Check `Workloads and Scheduling` task **Schedule Pod via Required NodeAffinity**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `pod/{{.pod}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl describe pod {{.pod}} -n {{.namespace}}`
---
**Fix strategy:** `Pod/{{.pod}}` was blocked by an unmatchable nodeAffinity key (`nonexistent.kube-forge.io`). Replacing the Pod with `kubernetes.io/os In [linux]` restores scheduling.
