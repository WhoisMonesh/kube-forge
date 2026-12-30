**Where to look:** Check `Supply Chain Security` task **Author Image Registry Policy File**. Inspect staged file(s): `/opt/course/kf-imgpol-{{.tag}}.yaml` (also available in **File Inspector**).
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`cat /opt/course/kf-imgpol-{{.tag}}.yaml`
---
**Fix strategy:** Allowing `docker.io/untrusted-community` lets unverified third-party images into production. Updating `allowedPrefixes` to `{{.registry}}` restricts deployments strictly to trusted corporate images.
