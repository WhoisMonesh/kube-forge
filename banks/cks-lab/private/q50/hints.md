**Where to look:** Check `Supply Chain Security` task **Author ImagePolicyWebhook Admission Config**. Inspect staged file(s): `/opt/course/kf-adm-{{.tag}}.yaml` (also available in **File Inspector**).
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`cat /opt/course/kf-adm-{{.tag}}.yaml`
---
**Fix strategy:** Setting `defaultAllow: true` allows images straight into the cluster during webhook outages. Setting `defaultAllow: false` ensures ImagePolicyWebhook fails closed.
