**Where to look:** Open the staged files for **SEV-1 Checkout CrashLoop, Selector Drift & PSA Violation**: `/opt/course/capstone/cap01/deployment.yaml`, `/opt/course/capstone/cap01/service.yaml`, `/opt/course/capstone/cap01/namespace.yaml` (use the **File Inspector** editor or terminal).
---
**How to inspect:** Run `ls -la /opt/course/capstone/cap01` and `grep -nE 'wrong|broken|old|bad|false|None|Delete|127\.0\.0\.1|blackhole|staging|unconfined|latest|DEBUG|100%' /opt/course/capstone/cap01/*` to spot every drifted setting.
---
**Fix strategy:** The hotfix deployed a non-existent container entrypoint, flipped the Service selector to `wrong-selector` (dropping all endpoints), and downgraded namespace PSA enforcement while enabling `privileged: true`. Restoring the entrypoint, hardening `securityContext`, aligning the selector, and enforcing `restricted` PSA clears the outage.
