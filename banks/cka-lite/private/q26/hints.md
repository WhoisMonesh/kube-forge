**Where to look:** Check `Troubleshooting` task **Export Cluster Nodes Summary Report**. Inspect staged file(s): `/opt/course/kf-{{.tag}}.txt` (also available in **File Inspector**).
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`cat /opt/course/kf-{{.tag}}.txt`
---
**Fix strategy:** `/opt/course/kf-{{.tag}}.txt` held a stale placeholder instead of current node readiness data. Writing `kubectl get nodes -o wide` produces an accurate pre-maintenance inventory.
