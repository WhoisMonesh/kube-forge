**Where to look:** Open the staged files for **SEV-1 Observability Log Pipeline & Fluent Bit Config Drop**: `/opt/course/capstone/cap20/fluent-bit.conf`, `/opt/course/capstone/cap20/pipeline-meta.json` (use the **File Inspector** editor or terminal).
---
**How to inspect:** Run `ls -la /opt/course/capstone/cap20` and `grep -nE 'wrong|broken|old|bad|false|None|Delete|127\.0\.0\.1|blackhole|staging|unconfined|latest|DEBUG|100%' /opt/course/capstone/cap20/*` to spot every drifted setting.
---
**Fix strategy:** Fluent Bit failed parsing container logs with `invalid_parser` and shipped logs plaintext to `blackhole.local:9999`.
