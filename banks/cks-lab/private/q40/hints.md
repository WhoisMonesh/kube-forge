**Where to look:** Check `Minimize Microservice Vulnerabilities` task **Remediate Privileged Container**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `pod/{{.pod}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].securityContext}{"\n"}'`
---
**Fix strategy:** `Pod/{{.pod}}` ran in `privileged: true` mode with near-host root access. Disabling privileged mode restores container isolation.
