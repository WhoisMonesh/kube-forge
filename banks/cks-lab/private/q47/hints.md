**Where to look:** Check `Supply Chain Security` task **Generate Trivy CLI Version & Policy Report**. Inspect staged file(s): `/opt/course/kf-trivy-{{.tag}}.txt` (also available in **File Inspector**).
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`cat /opt/course/kf-trivy-{{.tag}}.txt`
---
**Fix strategy:** `/opt/course/kf-trivy-{{.tag}}.txt` held a stale placeholder instead of scanner version evidence. Redirecting `trivy --version` captures current tooling provenance for compliance audits.
