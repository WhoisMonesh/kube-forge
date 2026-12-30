```bash
# 1. Diagnose all staged incident files
ls -la /opt/course/capstone/cap11 && head -n 60 /opt/course/capstone/cap11/pod.yaml

# 2. Apply surgical in-place fixes
sed -i.bak 's|hostPID: true|hostPID: false|g' /opt/course/capstone/cap11/pod.yaml && rm -f /opt/course/capstone/cap11/pod.yaml.bak
sed -i.bak 's|hostNetwork: true|hostNetwork: false|g' /opt/course/capstone/cap11/pod.yaml && rm -f /opt/course/capstone/cap11/pod.yaml.bak
sed -i.bak 's|readOnlyRootFilesystem: false|readOnlyRootFilesystem: true|g' /opt/course/capstone/cap11/pod.yaml && rm -f /opt/course/capstone/cap11/pod.yaml.bak
sed -i.bak 's|allowPrivilegeEscalation: true|allowPrivilegeEscalation: false|g' /opt/course/capstone/cap11/pod.yaml && rm -f /opt/course/capstone/cap11/pod.yaml.bak

# 3. Verify updated manifests
grep -n . /opt/course/capstone/cap11/*
```

**Root cause & fix:** Host namespace sharing (`hostPID`/`hostNetwork`), writable rootfs, and privilege escalation broke container isolation and violated baseline hardening.
