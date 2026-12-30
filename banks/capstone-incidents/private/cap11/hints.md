**Where to look:** Open the staged files for **SEV-1 Container Escape Exposure (hostPID, hostNetwork & Capabilities)**: `/opt/course/capstone/cap11/pod.yaml` (use the **File Inspector** editor or terminal).
---
**How to inspect:** Run `ls -la /opt/course/capstone/cap11` and `grep -nE 'wrong|broken|old|bad|false|None|Delete|127\.0\.0\.1|blackhole|staging|unconfined|latest|DEBUG|100%' /opt/course/capstone/cap11/*` to spot every drifted setting.
---
**Fix strategy:** Host namespace sharing (`hostPID`/`hostNetwork`), writable rootfs, and privilege escalation broke container isolation and violated baseline hardening.
