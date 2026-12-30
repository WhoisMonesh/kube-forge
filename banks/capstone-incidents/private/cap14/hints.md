**Where to look:** Open the staged files for **SEV-1 ConfigMap Mount Shadowing & Readiness Probe Failure**: `/opt/course/capstone/cap14/deploy.yaml`, `/opt/course/capstone/cap14/configmap.yaml` (use the **File Inspector** editor or terminal).
---
**How to inspect:** Run `ls -la /opt/course/capstone/cap14` and `grep -nE 'wrong|broken|old|bad|false|None|Delete|127\.0\.0\.1|blackhole|staging|unconfined|latest|DEBUG|100%' /opt/course/capstone/cap14/*` to spot every drifted setting.
---
**Fix strategy:** Mismatched `subPath: wrong.conf` prevented the ConfigMap key `app.conf` from mounting cleanly while `/bad-health` failed readiness permanently.
