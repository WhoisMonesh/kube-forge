**Where to look:** Open the staged files for **SEV-1 Cross-Namespace NetworkPolicy Blackhole**: `/opt/course/capstone/cap04/allow-frontend.yaml`, `/opt/course/capstone/cap04/egress-dns.yaml` (use the **File Inspector** editor or terminal).
---
**How to inspect:** Run `ls -la /opt/course/capstone/cap04` and `grep -nE 'wrong|broken|old|bad|false|None|Delete|127\.0\.0\.1|blackhole|staging|unconfined|latest|DEBUG|100%' /opt/course/capstone/cap04/*` to spot every drifted setting.
---
**Fix strategy:** The ingress policy selected `wrong-tier`, whitelisted `untrusted-ns`, and opened port `1234`, while DNS egress used `TCP/5353` instead of `UDP/53`.
