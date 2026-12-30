**Where to look:** Check `Application Design and Build` task **Native Sidecar Container**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `pod/{{.pod}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get pod {{.pod}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `Pod/{{.pod}}` ran `log-shipper` with `restartPolicy: Never`, so it exited before the app stayed up. Setting `restartPolicy: Always` turns it into a native Kubernetes sidecar.
