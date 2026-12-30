**Where to look:** Check `Cluster Setup` task **DoS-Protection Namespace ResourceQuota**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `resourcequota/sec-quota`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl describe resourcequota sec-quota -n {{.namespace}}`
---
**Fix strategy:** `ResourceQuota/sec-quota` allowed `200` pods, leaving the namespace vulnerable to DoS exhaustion. Patching `spec.hard.pods` to `"10"` enforces hard containment.
