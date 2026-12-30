**Where to look:** Check `Cluster Hardening` task **Enforce Baseline PSA with Restricted Audit**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `namespace/{{.namespace}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get namespace {{.namespace}} --show-labels`
---
**Fix strategy:** `Namespace/{{.namespace}}` enforced `privileged` with `baseline` auditing. Tightening to `enforce=baseline` and `audit=restricted` establishes safe staged hardening.
