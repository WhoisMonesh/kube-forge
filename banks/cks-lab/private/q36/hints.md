**Where to look:** Check `Minimize Microservice Vulnerabilities` task **Enforce Read-Only Root Filesystem**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `pod/{{.pod}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].securityContext}{"\n"}'`
---
**Fix strategy:** `Pod/{{.pod}}` allowed writes to its root filesystem. Setting `readOnlyRootFilesystem: true` blocks runtime binary tampering.
