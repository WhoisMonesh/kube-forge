**Where to look:** Check `Workloads and Scheduling` task **Multi-Container Logging Sidecar Pod**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `pod/{{.pod}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get pod {{.pod}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `Pod/{{.pod}}` ran legacy sidecar name `legacy-tailer`. Recreating it with `log-shipper` restores logging contract compliance.
