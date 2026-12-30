**Where to look:** Open the staged files for **SEV-1 Gateway API HTTPRoute, Backend Port & TLS Outage**: `/opt/course/capstone/cap02/gateway.yaml`, `/opt/course/capstone/cap02/httproute.yaml`, `/opt/course/capstone/cap02/service.yaml` (use the **File Inspector** editor or terminal).
---
**How to inspect:** Run `ls -la /opt/course/capstone/cap02` and `grep -nE 'wrong|broken|old|bad|false|None|Delete|127\.0\.0\.1|blackhole|staging|unconfined|latest|DEBUG|100%' /opt/course/capstone/cap02/*` to spot every drifted setting.
---
**Fix strategy:** The Gateway listener dropped TLS protocol down to `HTTP` with an expired certificate ref, while `HTTPRoute` attached to `staging-gw` and pointed to dead backend port `9999` instead of `{{.port}}`.
