**Where to look:** Check `Monitoring, Logging and Runtime Security` task **Falco Rule: /etc/shadow Access**. Inspect staged file(s): `/opt/course/kf-fshd-{{.tag}}.yaml` (also available in **File Inspector**).
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`cat /opt/course/kf-fshd-{{.tag}}.yaml`
---
**Fix strategy:** Watching `/etc/hostname` at `INFO` level ignored credential theft attempts targeting password hashes. Updating the condition to `/etc/shadow` with `CRITICAL` severity catches sensitive file reads immediately.
