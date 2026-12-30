**Where to look:** Check `Application Environment, Configuration and Security` task **Harden App ServiceAccount Token Mounting**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `sa/{{.sa}}`, `serviceaccount/{{.sa}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get serviceaccount {{.sa}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `ServiceAccount/{{.sa}}` automounted cluster tokens unnecessarily. Patching `automountServiceAccountToken` to `false` reduces credential exposure.
