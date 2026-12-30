**Where to look:** Open the staged files for **SEV-1 StatefulSet Database PVC Pending & StorageClass Mismatch**: `/opt/course/capstone/cap13/storageclass.yaml`, `/opt/course/capstone/cap13/statefulset.yaml` (use the **File Inspector** editor or terminal).
---
**How to inspect:** Run `ls -la /opt/course/capstone/cap13` and `grep -nE 'wrong|broken|old|bad|false|None|Delete|127\.0\.0\.1|blackhole|staging|unconfined|latest|DEBUG|100%' /opt/course/capstone/cap13/*` to spot every drifted setting.
---
**Fix strategy:** Wrong StorageClass (`old-hdd`), read-only access mode, wrong headless service name, and destructive `Delete` reclaim policy prevented safe database scheduling and persistence.
