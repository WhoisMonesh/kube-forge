**Where to look:** Open the staged files for **SEV-1 CoreDNS Loop, ndots Drift & Upstream Outage**: `/opt/course/capstone/cap03/Corefile`, `/opt/course/capstone/cap03/coredns-deploy.yaml` (use the **File Inspector** editor or terminal).
---
**How to inspect:** Run `ls -la /opt/course/capstone/cap03` and `grep -nE 'wrong|broken|old|bad|false|None|Delete|127\.0\.0\.1|blackhole|staging|unconfined|latest|DEBUG|100%' /opt/course/capstone/cap03/*` to spot every drifted setting.
---
**Fix strategy:** CoreDNS forwarded queries to `127.0.0.1` (triggering a forwarding loop), was scaled to `0` replicas, and checked liveness on wrong port `9099` instead of `8080`.
