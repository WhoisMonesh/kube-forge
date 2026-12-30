**Where to look:** Check `Cluster Architecture, Installation and Configuration` task **Assign Pod to system-cluster-critical Priority**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `pod/{{.pod}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.priorityClassName}{"\n"}'`
---
**Fix strategy:** `Pod/{{.pod}}` ran with `default-low` priority, risking preemption under memory pressure. Recreating the Pod with `system-cluster-critical` protects it.
