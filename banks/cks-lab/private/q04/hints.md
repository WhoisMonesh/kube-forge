**Where to look:** Check `Minimize Microservice Vulnerabilities` task **Drop ALL Linux Capabilities & Read-Only RootFS**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `pod/{{.pod}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].securityContext}{"\n"}'`
---
**Fix strategy:** `Pod/{{.pod}}` retained default Linux capabilities and a writable root filesystem. Dropping `ALL` capabilities, enabling `readOnlyRootFilesystem`, and blocking privilege escalation hardens the container.
