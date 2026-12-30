**Where to look:** Open the staged files for **SEV-1 API Audit Policy & Falco Runtime Detection Blindspot**: `/opt/course/capstone/cap10/audit-policy.yaml`, `/opt/course/capstone/cap10/falco-local.yaml` (use the **File Inspector** editor or terminal).
---
**How to inspect:** Run `ls -la /opt/course/capstone/cap10` and `grep -nE 'wrong|broken|old|bad|false|None|Delete|127\.0\.0\.1|blackhole|staging|unconfined|latest|DEBUG|100%' /opt/course/capstone/cap10/*` to spot every drifted setting.
---
**Fix strategy:** `level: None` silenced Secret access audit trails while Falco watched a nonexistent `noop_bin` process at `DEBUG` priority.
