**Where to look:** Open the staged files for **SEV-1 Helm Release Values & Kustomize Overlay Drift**: `/opt/course/capstone/cap15/values-prod.yaml`, `/opt/course/capstone/cap15/kustomization.yaml` (use the **File Inspector** editor or terminal).
---
**How to inspect:** Run `ls -la /opt/course/capstone/cap15` and `grep -nE 'wrong|broken|old|bad|false|None|Delete|127\.0\.0\.1|blackhole|staging|unconfined|latest|DEBUG|100%' /opt/course/capstone/cap15/*` to spot every drifted setting.
---
**Fix strategy:** Production Helm overrides deployed 1 under-provisioned replica without TLS, and Kustomize pushed manifests into `staging` instead of `{{.env}}`.
