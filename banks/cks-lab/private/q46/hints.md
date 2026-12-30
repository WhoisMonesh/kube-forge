**Where to look:** Check `Supply Chain Security` task **Attach imagePullSecrets to ServiceAccount**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `sa/{{.sa}}`, `serviceaccount/{{.sa}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get serviceaccount {{.sa}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `ServiceAccount/{{.sa}}` referenced retired pull secret `stale-regcred`. Patching `imagePullSecrets` to `{{.secret}}` restores authenticated registry pulls.
