**Where to look:** Check `Minimize Microservice Vulnerabilities` task **Disable Automounted SA Token on Pod**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `pod/{{.pod}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.automountServiceAccountToken}{"\n"}'`
---
**Fix strategy:** `Pod/{{.pod}}` automounted a ServiceAccount token it does not need. Setting `automountServiceAccountToken: false` prevents token theft on compromise.
