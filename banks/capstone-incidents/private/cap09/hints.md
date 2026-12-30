**Where to look:** Open the staged files for **SEV-1 Over-Privileged RBAC Escalation & ServiceAccount Token Leak**: `/opt/course/capstone/cap09/role.yaml`, `/opt/course/capstone/cap09/sa.yaml`, `/opt/course/capstone/cap09/binding.yaml` (use the **File Inspector** editor or terminal).
---
**How to inspect:** Run `ls -la /opt/course/capstone/cap09` and `grep -nE 'wrong|broken|old|bad|false|None|Delete|127\.0\.0\.1|blackhole|staging|unconfined|latest|DEBUG|100%' /opt/course/capstone/cap09/*` to spot every drifted setting.
---
**Fix strategy:** Wildcard RBAC rules granted full namespace takeover privileges, `automountServiceAccountToken: true` unnecessarily exposed credentials to pods, and the binding pointed at `wrong-sa`.
