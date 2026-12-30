**Where to look:** Check `Cluster Hardening` task **PSA Audit & Warn Labels for Migration**. Inspect live resource(s): `namespace/{{.namespace}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get namespace {{.namespace}} --show-labels`
---
**Fix strategy:** `Namespace/{{.namespace}}` audited/warned only at `baseline`. Raising both labels to `restricted` exposes policy violations safely before enforcement.
