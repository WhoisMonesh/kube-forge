**Where to look:** Check `Monitoring, Logging and Runtime Security` task **Export Security Namespace Inventory**. Inspect staged file(s): `/opt/course/kf-inv-{{.tag}}.txt` (also available in **File Inspector**).
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`cat /opt/course/kf-inv-{{.tag}}.txt`
---
**Fix strategy:** `/opt/course/kf-inv-{{.tag}}.txt` held only a placeholder comment. Exporting live namespaces with labels gives auditors accurate visibility into Pod Security Admission coverage.
