**Where to look:** Check `System Hardening` task **Author Custom Localhost Seccomp Profile JSON**. Inspect staged file(s): `/opt/course/kf-seccomp-{{.tag}}.json` (also available in **File Inspector**).
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`cat /opt/course/kf-seccomp-{{.tag}}.json`
---
**Fix strategy:** A `defaultAction` of `SCMP_ACT_ALLOW` permits every unlisted syscall, defeating allowlisting. Changing it to `SCMP_ACT_ERRNO` blocks unlisted syscalls while keeping explicitly allowed calls working.
