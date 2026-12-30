```bash
# 1. Diagnose all staged incident files
ls -la /opt/course/capstone/cap08 && head -n 60 /opt/course/capstone/cap08/pdb.yaml

# 2. Apply surgical in-place fixes
sed -i.bak 's|minAvailable: 100%|minAvailable: 1|g' /opt/course/capstone/cap08/pdb.yaml && rm -f /opt/course/capstone/cap08/pdb.yaml.bak
sed -i.bak 's|value: 10|value: 100000|g' /opt/course/capstone/cap08/priorityclass.yaml && rm -f /opt/course/capstone/cap08/priorityclass.yaml.bak
sed -i.bak 's|globalDefault: true|globalDefault: false|g' /opt/course/capstone/cap08/priorityclass.yaml && rm -f /opt/course/capstone/cap08/priorityclass.yaml.bak

# 3. Verify updated manifests
grep -n . /opt/course/capstone/cap08/*
```

**Root cause & fix:** Setting `minAvailable: 100%` prevented voluntary evictions during drains, and `globalDefault: true` with value `10` misclassified all default workloads while starving critical routers.
