**Where to look:** Check `Minimize Microservice Vulnerabilities` task **Grant Only NET_BIND_SERVICE After Dropping ALL**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `pod/{{.pod}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].securityContext.capabilities}{"\n"}'`
---
**Fix strategy:** `Pod/{{.pod}}` dropped only `NET_RAW` and added dangerous `SYS_ADMIN`. Dropping `ALL` and adding only `NET_BIND_SERVICE` adheres to least privilege.
