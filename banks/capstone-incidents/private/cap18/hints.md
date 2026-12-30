**Where to look:** Open the staged files for **SEV-1 HPA & Autoscaling Target Thrash Incident**: `/opt/course/capstone/cap18/hpa.yaml` (use the **File Inspector** editor or terminal).
---
**How to inspect:** Run `ls -la /opt/course/capstone/cap18` and `grep -nE 'wrong|broken|old|bad|false|None|Delete|127\.0\.0\.1|blackhole|staging|unconfined|latest|DEBUG|100%' /opt/course/capstone/cap18/*` to spot every drifted setting.
---
**Fix strategy:** HPA watched nonexistent Deployment `old-search-v0`, capped scaling at `1` replica, and used a 5% CPU threshold causing thrashing.
