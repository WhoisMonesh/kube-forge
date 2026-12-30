**Where to look:** Open the staged files for **SEV-1 Image Supply-Chain Policy & Seccomp Profile Drift**: `/opt/course/capstone/cap12/deploy.yaml`, `/opt/course/capstone/cap12/verify-policy.json` (use the **File Inspector** editor or terminal).
---
**How to inspect:** Run `ls -la /opt/course/capstone/cap12` and `grep -nE 'wrong|broken|old|bad|false|None|Delete|127\.0\.0\.1|blackhole|staging|unconfined|latest|DEBUG|100%' /opt/course/capstone/cap12/*` to spot every drifted setting.
---
**Fix strategy:** Unconfined seccomp, mutable `:latest` tag, and disabled signature/CVE admission gates exposed production to unverified supply-chain artifacts.
