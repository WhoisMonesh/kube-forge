**Where to look:** Open the staged files for **SEV-1 kube-apiserver Static Pod & Cert Permission Outage**: `/opt/course/capstone/cap05/kube-apiserver.yaml`, `/opt/course/capstone/cap05/pki-audit.json` (use the **File Inspector** editor or terminal).
---
**How to inspect:** Run `ls -la /opt/course/capstone/cap05` and `grep -nE 'wrong|broken|old|bad|false|None|Delete|127\.0\.0\.1|blackhole|staging|unconfined|latest|DEBUG|100%' /opt/course/capstone/cap05/*` to spot every drifted setting.
---
**Fix strategy:** The static pod pointed to wrong etcd port `2399`, left anonymous auth and `AlwaysAllow` enabled, and the rotated PKI key metadata recorded world-readable permissions.
