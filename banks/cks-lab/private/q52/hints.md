**Where to look:** Check `Monitoring, Logging and Runtime Security` task **Audit Policy Logging ConfigMaps RequestResponse**. Inspect staged file(s): `/opt/course/kf-audcm-{{.tag}}.yaml` (also available in **File Inspector**).
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`cat /opt/course/kf-audcm-{{.tag}}.yaml`
---
**Fix strategy:** Logging `configmaps` at `Metadata` omits the actual before/after configuration diff needed for forensic investigations. Raising it to `RequestResponse` records full payload changes.
