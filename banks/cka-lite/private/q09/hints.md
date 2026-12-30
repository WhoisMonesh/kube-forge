**Where to look:** Check `Workloads and Scheduling` task **Namespace ResourceQuota Limit**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `resourcequota/{{.quota}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl describe resourcequota {{.quota}} -n {{.namespace}}`
---
**Fix strategy:** `ResourceQuota/{{.quota}}` allowed up to `100` pods, exceeding the tenant guardrails. Patching `spec.hard.pods` live to `"{{.pods}}"` enforces the approved ceiling.
