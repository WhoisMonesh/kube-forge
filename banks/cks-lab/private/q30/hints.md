**Where to look:** Check `System Hardening` task **Author Host Hardening Checklist**. Inspect staged file(s): `/opt/course/kf-harden-{{.tag}}.md` (also available in **File Inspector**).
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`cat /opt/course/kf-harden-{{.tag}}.md`
---
**Fix strategy:** Allowing `PermitRootLogin yes` exposes worker nodes to credential-stuffing attacks against UID 0 and weakens audit attribution. Changing it to `PermitRootLogin no` enforces non-root SSH access with auditable `sudo`.
