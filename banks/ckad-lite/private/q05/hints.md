**Where to look:** Check `Application Observability and Maintenance` task **Readiness Probe Delay**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `pod/{{.pod}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl describe pod {{.pod}} -n {{.namespace}}`
---
**Fix strategy:** `Pod/{{.pod}}` marked itself unready immediately because `initialDelaySeconds` was `0`. Updating the readiness probe delay to `{{.delay}}` seconds gives the app time to warm up.
