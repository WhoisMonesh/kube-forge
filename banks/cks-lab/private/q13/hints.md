**Where to look:** Check `Cluster Setup` task **Restrict Secrets Count in Sensitive Namespace**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `resourcequota/secrets-cap`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl describe resourcequota secrets-cap -n {{.namespace}}`
---
**Fix strategy:** `ResourceQuota/secrets-cap` allowed `100` Secrets. Patching `spec.hard.secrets` to `"5"` restricts secret sprawl.
