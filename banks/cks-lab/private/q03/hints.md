**Where to look:** Check `System Hardening` task **Deploy Non-Root Seccomp-Profiled Pod**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `pod/{{.pod}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.securityContext}{"\n"}'`
---
**Fix strategy:** `Pod/{{.pod}}` ran as UID `0` with `Unconfined` seccomp. Recreating it with `runAsUser: {{.uid}}` and `RuntimeDefault` seccomp enforces syscall isolation.
