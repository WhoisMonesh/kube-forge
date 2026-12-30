**Where to look:** Check `Application Environment, Configuration and Security` task **Container Resource Requests & Limits**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `pod/{{.pod}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].resources}{"\n"}'`
---
**Fix strategy:** `Pod/{{.pod}}` had an undersized `32Mi` memory limit. Updating `limits.memory` to `{{.memLim}}` while preserving `requests.memory` prevents OOM throttling.
