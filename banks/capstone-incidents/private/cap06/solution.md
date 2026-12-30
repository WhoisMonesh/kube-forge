```bash
# 1. Diagnose all staged incident files
ls -la /opt/course/capstone/cap06 && head -n 60 /opt/course/capstone/cap06/10-kubeadm.conf

# 2. Apply surgical in-place fixes
sed -i.bak 's|Restart=no|Restart=always|g' /opt/course/capstone/cap06/10-kubeadm.conf && rm -f /opt/course/capstone/cap06/10-kubeadm.conf.bak
sed -i.bak 's|/var/lib/kubelet/broken.yaml|/var/lib/kubelet/config.yaml|g' /opt/course/capstone/cap06/10-kubeadm.conf && rm -f /opt/course/capstone/cap06/10-kubeadm.conf.bak
sed -i.bak 's|cgroupDriver: cgroupfs|cgroupDriver: {{.cgroup}}|g' /opt/course/capstone/cap06/config.yaml && rm -f /opt/course/capstone/cap06/config.yaml.bak
sed -i.bak 's|enabled: true|enabled: false|g' /opt/course/capstone/cap06/config.yaml && rm -f /opt/course/capstone/cap06/config.yaml.bak
sed -i.bak 's|mode: AlwaysAllow|mode: Webhook|g' /opt/course/capstone/cap06/config.yaml && rm -f /opt/course/capstone/cap06/config.yaml.bak
sed -i.bak 's|rotateCertificates: false|rotateCertificates: true|g' /opt/course/capstone/cap06/config.yaml && rm -f /opt/course/capstone/cap06/config.yaml.bak

# 3. Verify updated manifests
grep -n . /opt/course/capstone/cap06/*
```

**Root cause & fix:** The systemd unit pointed kubelet at a missing config file with `Restart=no`, while `config.yaml` reverted to `cgroupfs`, anonymous auth, `AlwaysAllow`, and disabled cert rotation.
