**Where to look:** Check `Supply Chain Security` task **Pin Container Image by Immutable Digest**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `pod/{{.pod}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].image}{"\n"}'`
---
**Fix strategy:** `Pod/{{.pod}}` ran mutable tag `nginx:latest`. Pinning the container image to an immutable SHA-256 digest guarantees supply-chain integrity.
