**Where to look:** Check `Minimize Microservice Vulnerabilities` task **Enforce runAsNonRoot on Deployment**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `deployment/{{.dep}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get deployment {{.dep}} -n {{.namespace}} -o jsonpath='{.spec.template.spec.securityContext}{"\n"}'`
---
**Fix strategy:** `Deployment/{{.dep}}` set `runAsNonRoot: false`, permitting root containers. Patching `runAsNonRoot: true` enforces non-root execution across all replicas.
