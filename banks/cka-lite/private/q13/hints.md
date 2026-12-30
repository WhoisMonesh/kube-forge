**Where to look:** Check `Workloads and Scheduling` task **Pod Tolerating Dedicated Taint**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `pod/{{.pod}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl describe pod {{.pod}} -n {{.namespace}}`
---
**Fix strategy:** `Pod/{{.pod}}` carried a mismatched toleration (`wrong-key`/`PreferNoSchedule`) and could not schedule onto dedicated tainted nodes. Replacing the Pod with the matching `{{.taintKey}}={{.taintVal}}:NoSchedule` toleration fixes scheduling.
