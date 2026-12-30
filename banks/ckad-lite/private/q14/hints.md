**Where to look:** Check `Application Environment, Configuration and Security` task **Pod SecurityContext Non-Root**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `pod/{{.pod}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.securityContext}{"\n"}'`
---
**Fix strategy:** `Pod/{{.pod}}` executed as root (`runAsUser: 0`). Replacing it with `runAsNonRoot: true` and `runAsUser: {{.uid}}` enforces non-root execution.
