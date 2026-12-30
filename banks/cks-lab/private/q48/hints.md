**Where to look:** Check `Supply Chain Security` task **Dockerfile Hardening Checklist**. Inspect staged file(s): `/opt/course/kf-df-{{.tag}}.md` (also available in **File Inspector**).
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`cat /opt/course/kf-df-{{.tag}}.md`
---
**Fix strategy:** Instructing builds to ship with `USER root` violates container least privilege. Switching the baseline to `USER 1000` ensures images default to non-root execution.
