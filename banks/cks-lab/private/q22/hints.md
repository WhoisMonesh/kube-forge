**Where to look:** Check `Cluster Hardening` task **Export ClusterRoleBinding Audit Inventory**. Inspect staged file(s): `/opt/course/kf-rbac-{{.tag}}.txt` (also available in **File Inspector**).
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`cat /opt/course/kf-rbac-{{.tag}}.txt`
---
**Fix strategy:** `/opt/course/kf-rbac-{{.tag}}.txt` contained only a stale placeholder. Exporting live `clusterrolebindings` gives auditors an accurate snapshot of privileged bindings.
