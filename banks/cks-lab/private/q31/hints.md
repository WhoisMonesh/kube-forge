**Where to look:** Check `System Hardening` task **Enforce Host Namespace Isolation on Pod**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `pod/{{.pod}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='hostPID={.spec.hostPID} hostNetwork={.spec.hostNetwork}{"\n"}'`
---
**Fix strategy:** `Pod/{{.pod}}` shared the node's PID and network namespaces. Recreating it with `hostPID: false` and `hostNetwork: false` restores container isolation.
