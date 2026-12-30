**Where to look:** Check `Application Environment, Configuration and Security` task **Create Opaque Secret**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `secret/{{.secret}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get secret {{.secret}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `Secret/{{.secret}}` still carried the retired `LEGACY_TOKEN` entry. Recreating it live with `{{.key}}` removes the stale token and stores the base64-encoded credential.
