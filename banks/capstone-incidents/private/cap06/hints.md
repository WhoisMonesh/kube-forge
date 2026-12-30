**Where to look:** Open the staged files for **SEV-1 Kubelet Systemd Unit & Config Drift on Worker Node**: `/opt/course/capstone/cap06/10-kubeadm.conf`, `/opt/course/capstone/cap06/config.yaml` (use the **File Inspector** editor or terminal).
---
**How to inspect:** Run `ls -la /opt/course/capstone/cap06` and `grep -nE 'wrong|broken|old|bad|false|None|Delete|127\.0\.0\.1|blackhole|staging|unconfined|latest|DEBUG|100%' /opt/course/capstone/cap06/*` to spot every drifted setting.
---
**Fix strategy:** The systemd unit pointed kubelet at a missing config file with `Restart=no`, while `config.yaml` reverted to `cgroupfs`, anonymous auth, `AlwaysAllow`, and disabled cert rotation.
