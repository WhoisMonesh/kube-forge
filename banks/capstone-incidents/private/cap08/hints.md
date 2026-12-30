**Where to look:** Open the staged files for **SEV-1 Scheduler Priority, Drain Deadlock & PDB Lockout**: `/opt/course/capstone/cap08/pdb.yaml`, `/opt/course/capstone/cap08/priorityclass.yaml` (use the **File Inspector** editor or terminal).
---
**How to inspect:** Run `ls -la /opt/course/capstone/cap08` and `grep -nE 'wrong|broken|old|bad|false|None|Delete|127\.0\.0\.1|blackhole|staging|unconfined|latest|DEBUG|100%' /opt/course/capstone/cap08/*` to spot every drifted setting.
---
**Fix strategy:** Setting `minAvailable: 100%` prevented voluntary evictions during drains, and `globalDefault: true` with value `10` misclassified all default workloads while starving critical routers.
