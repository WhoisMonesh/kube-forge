**Where to look:** Check `Minimize Microservice Vulnerabilities` task **Triple-Hardened Payment Pod**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `pod/{{.pod}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='podSC={.spec.securityContext} ctrSC={.spec.containers[0].securityContext}{"`
---
**Fix strategy:** `Pod/{{.pod}}` violated five Restricted Pod Security standards (`runAsNonRoot`, `readOnlyRootFilesystem`, `allowPrivilegeEscalation`, `capabilities.drop`, and `seccompProfile`). Replacing the Pod with all five controls enforced brings it into PCI compliance.
