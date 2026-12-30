**Where to look:** Check `Cluster Architecture, Installation and Configuration` task **Export API Version Inventory**. Inspect staged file(s): `/opt/course/kf-{{.tag}}.txt` (also available in **File Inspector**).
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`cat /opt/course/kf-{{.tag}}.txt`
---
**Fix strategy:** `/opt/course/kf-{{.tag}}.txt` held only a stale comment instead of current API discovery output. Running `kubectl api-resources` captures the live resource list for upgrade compatibility checks.
