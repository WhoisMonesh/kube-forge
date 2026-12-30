**Where to look:** Open the staged files for **SEV-1 ResourceQuota, LimitRange & OOMKilled Payment Pod**: `/opt/course/capstone/cap17/deployment.yaml`, `/opt/course/capstone/cap17/quota.yaml` (use the **File Inspector** editor or terminal).
---
**How to inspect:** Run `ls -la /opt/course/capstone/cap17` and `grep -nE 'wrong|broken|old|bad|false|None|Delete|127\.0\.0\.1|blackhole|staging|unconfined|latest|DEBUG|100%' /opt/course/capstone/cap17/*` to spot every drifted setting.
---
**Fix strategy:** An undersized `16Mi` limit triggered OOMKills while the namespace quota capped pods at `1` and memory at `128Mi`, blocking rolling updates.
