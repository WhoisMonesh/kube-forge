**Where to look:** Check `Storage` task **Create Secret & Inject Environment Variable**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `secret/{{.secret}}`, `pod/{{.pod}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get pod {{.pod}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `Pod/{{.pod}}` referenced nonexistent Secret `wrong-secret-name`. Recreating the Pod referencing `{{.secret}}` restores credential injection.
