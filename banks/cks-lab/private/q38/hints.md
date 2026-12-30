**Where to look:** Check `Minimize Microservice Vulnerabilities` task **Read-Only RootFS with Writable /tmp**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `pod/{{.pod}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get pod {{.pod}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `Pod/{{.pod}}` ran with a writable root filesystem and misplaced `/opt/bad-tmp` mount. Enabling `readOnlyRootFilesystem: true` with an `emptyDir` mounted at `/tmp` hardens runtime writes.
