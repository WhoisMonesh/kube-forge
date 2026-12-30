**Where to look:** Check `Monitoring, Logging and Runtime Security` task **Audit Policy Ignoring Health Checks**. Inspect staged file(s): `/opt/course/kf-audh-{{.tag}}.yaml` (also available in **File Inspector**).
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`cat /opt/course/kf-audh-{{.tag}}.yaml`
---
**Fix strategy:** Verbose logging of high-frequency kubelet `/healthz*` probes bloated audit storage and buried real security events. Changing that rule to `level: None` drops probe noise cleanly.
