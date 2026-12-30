```bash
# 1. Diagnose all staged incident files
ls -la /opt/course/capstone/cap09 && head -n 60 /opt/course/capstone/cap09/role.yaml

# 2. Apply surgical in-place fixes
sed -i.bak 's|apiGroups: \["\*"\]|apiGroups: ["apps"]|g' /opt/course/capstone/cap09/role.yaml && rm -f /opt/course/capstone/cap09/role.yaml.bak
sed -i.bak 's|resources: \["\*"\]|resources: ["deployments"]|g' /opt/course/capstone/cap09/role.yaml && rm -f /opt/course/capstone/cap09/role.yaml.bak
sed -i.bak 's|verbs: \["\*"\]|verbs: ["get", "list", "watch"]|g' /opt/course/capstone/cap09/role.yaml && rm -f /opt/course/capstone/cap09/role.yaml.bak
sed -i.bak 's|automountServiceAccountToken: true|automountServiceAccountToken: false|g' /opt/course/capstone/cap09/sa.yaml && rm -f /opt/course/capstone/cap09/sa.yaml.bak
sed -i.bak 's|name: wrong-sa|name: {{.sa}}|g' /opt/course/capstone/cap09/binding.yaml && rm -f /opt/course/capstone/cap09/binding.yaml.bak

# 3. Verify updated manifests
grep -n . /opt/course/capstone/cap09/*
```

**Root cause & fix:** Wildcard RBAC rules granted full namespace takeover privileges, `automountServiceAccountToken: true` unnecessarily exposed credentials to pods, and the binding pointed at `wrong-sa`.
