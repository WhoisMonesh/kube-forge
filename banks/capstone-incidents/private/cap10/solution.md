```bash
# 1. Diagnose all staged incident files
ls -la /opt/course/capstone/cap10 && head -n 60 /opt/course/capstone/cap10/audit-policy.yaml

# 2. Apply surgical in-place fixes
sed -i.bak 's|level: None|level: Metadata|g' /opt/course/capstone/cap10/audit-policy.yaml && rm -f /opt/course/capstone/cap10/audit-policy.yaml.bak
sed -i.bak 's|noop_bin|apk, apt-get, yum|g' /opt/course/capstone/cap10/falco-local.yaml && rm -f /opt/course/capstone/cap10/falco-local.yaml.bak
sed -i.bak 's|priority: DEBUG|priority: ERROR|g' /opt/course/capstone/cap10/falco-local.yaml && rm -f /opt/course/capstone/cap10/falco-local.yaml.bak

# 3. Verify updated manifests
grep -n . /opt/course/capstone/cap10/*
```

**Root cause & fix:** `level: None` silenced Secret access audit trails while Falco watched a nonexistent `noop_bin` process at `DEBUG` priority.
