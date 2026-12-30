**Where to look:** Check `Supply Chain Security` task **Replace :latest with Pinned Version Tag**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `pod/{{.pod}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].image}{"\n"}'`
---
**Fix strategy:** `Pod/{{.pod}}` used mutable tag `busybox:latest`. Pinning it live to `busybox:1.37` ensures deterministic deployments.
