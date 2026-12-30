**Where to look:** Check `Workloads and Scheduling` task **Pod with InitContainer Writing Shared File**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `pod/{{.pod}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get pod {{.pod}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `Pod/{{.pod}}` carried drifted initContainer `broken-init`. Recreating it with initContainer `prepare` aligns with workload expectations.
