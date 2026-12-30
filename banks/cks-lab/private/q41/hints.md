**Where to look:** Check `Minimize Microservice Vulnerabilities` task **Move Plaintext DB Password to Secret**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `pod/{{.pod}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].env[0]}{"\n"}'`
---
**Fix strategy:** `Pod/{{.pod}}` hardcoded `DB_PASSWORD` in plaintext inside the pod spec. Replacing it with `secretKeyRef` referencing `Secret/{{.secret}}` eliminates plaintext exposure.
