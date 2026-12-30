**Where to look:** Check `Cluster Hardening` task **Disable Token Automount on ServiceAccount**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `sa/{{.sa}}`, `serviceaccount/{{.sa}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get serviceaccount {{.sa}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `ServiceAccount/{{.sa}}` automounted API credentials by default. Patching `automountServiceAccountToken` to `false` hardens pods bound to this identity.
