**Where to look:** Check `Troubleshooting` task **Fix Read-Only RootFS Cache Mount**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `pod/{{.pod}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get pod {{.pod}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `Pod/{{.pod}}` had `readOnlyRootFilesystem: false` and mounted its scratch volume at `/var/wrong-cache`. Hardening the root filesystem to read-only while mounting writable cache at `/tmp` resolves both security and runtime failures.
