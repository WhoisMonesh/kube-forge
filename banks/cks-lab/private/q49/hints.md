**Where to look:** Check `Supply Chain Security` task **Enforce imagePullPolicy Always**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `pod/{{.pod}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].imagePullPolicy}{"\n"}'`
---
**Fix strategy:** `Pod/{{.pod}}` set `imagePullPolicy: Never`, risking execution of stale/unverified cached images. Recreating it with `Always` ensures fresh registry pulls.
