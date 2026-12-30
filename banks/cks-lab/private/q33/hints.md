**Where to look:** Check `System Hardening` task **Set Non-Root UID and fsGroup**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `pod/{{.pod}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.securityContext}{"\n"}'`
---
**Fix strategy:** `Pod/{{.pod}}` ran with UID/fsGroup `0`. Recreating it with `runAsUser: {{.uid}}` and `fsGroup: {{.uid}}` enforces non-root volume ownership.
