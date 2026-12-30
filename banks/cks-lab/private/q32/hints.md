**Where to look:** Check `System Hardening` task **Drop ALL Capabilities on Deployment**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `deployment/{{.dep}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get deployment {{.dep}} -n {{.namespace}} -o jsonpath='{.spec.template.spec.containers[0].securityContext}{"\n"}'`
---
**Fix strategy:** `Deployment/{{.dep}}` dropped only `MKNOD`, leaving broad Linux capabilities active. Patching `capabilities.drop` to `["ALL"]` minimizes attack surface.
