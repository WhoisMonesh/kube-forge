**Where to look:** Check `Monitoring, Logging and Runtime Security` task **Audit Policy Logging RBAC Role Changes**. Inspect staged file(s): `/opt/course/kf-audrb-{{.tag}}.yaml` (also available in **File Inspector**).
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`cat /opt/course/kf-audrb-{{.tag}}.yaml`
---
**Fix strategy:** RBAC privilege escalations went unlogged because the policy targeted an obsolete API group with `level: None`. Auditing `rbac.authorization.k8s.io` role and binding resources at `RequestResponse` provides a full forensic trail.
