**Where to look:** Open the staged files for **SEV-1 etcd Snapshot Config & Encryption Provider Drift**: `/opt/course/capstone/cap07/encryption-config.yaml`, `/opt/course/capstone/cap07/etcd-backup.service` (use the **File Inspector** editor or terminal).
---
**How to inspect:** Run `ls -la /opt/course/capstone/cap07` and `grep -nE 'wrong|broken|old|bad|false|None|Delete|127\.0\.0\.1|blackhole|staging|unconfined|latest|DEBUG|100%' /opt/course/capstone/cap07/*` to spot every drifted setting.
---
**Fix strategy:** Putting `identity: {}` first wrote new Secrets in plaintext to etcd, and `ETCDCTL_API=2` with `RETENTION=0d` broke v3 snapshot lifecycle compliance.
