**Where to look:** Check `Monitoring, Logging and Runtime Security` task **Add Readiness Probe to Security Agent**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `pod/{{.pod}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl describe pod {{.pod}} -n {{.namespace}}`
---
**Fix strategy:** `Pod/{{.pod}}` failed readiness checks because `httpGet.path` hit `/broken-ready`. Updating it to `/` restores healthy agent readiness.
