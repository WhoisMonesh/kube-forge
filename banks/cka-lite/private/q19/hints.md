**Where to look:** Check `Troubleshooting` task **Fix CrashLooping Pod Command**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `pod/{{.pod}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl describe pod {{.pod}} -n {{.namespace}}`
`kubectl get secrets -n {{.namespace}}`
---
**Fix strategy:** Dual startup fault: `Pod/{{.pod}}` executed `/bin/nonexistent_cmd` and referenced retired Secret `db-creds-stale` instead of `db-creds`. Fixing both fields in the replaced Pod restores `Running` status.
