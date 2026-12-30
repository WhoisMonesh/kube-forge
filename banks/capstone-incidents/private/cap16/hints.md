**Where to look:** Open the staged files for **SEV-1 CronJob Backup Concurrency Pileup & History Exhaustion**: `/opt/course/capstone/cap16/cronjob.yaml` (use the **File Inspector** editor or terminal).
---
**How to inspect:** Run `ls -la /opt/course/capstone/cap16` and `grep -nE 'wrong|broken|old|bad|false|None|Delete|127\.0\.0\.1|blackhole|staging|unconfined|latest|DEBUG|100%' /opt/course/capstone/cap16/*` to spot every drifted setting.
---
**Fix strategy:** Running every minute with `Allow` concurrency spawned overlapping backup jobs and bloated Job history retention.
