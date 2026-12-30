**Where to look:** Check `Cluster Architecture, Installation and Configuration` task **Disable ServiceAccount Token Automount**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `sa/{{.sa}}`, `serviceaccount/{{.sa}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get serviceaccount {{.sa}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `ServiceAccount/{{.sa}}` automounted API tokens by default (`true`), expanding blast radius. Patching `automountServiceAccountToken` to `false` hardens pods using this account.
