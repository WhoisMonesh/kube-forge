```bash
# 1. Diagnose all staged incident files
ls -la /opt/course/capstone/cap13 && head -n 60 /opt/course/capstone/cap13/storageclass.yaml

# 2. Apply surgical in-place fixes
sed -i.bak 's|reclaimPolicy: Delete|reclaimPolicy: Retain|g' /opt/course/capstone/cap13/storageclass.yaml && rm -f /opt/course/capstone/cap13/storageclass.yaml.bak
sed -i.bak 's|volumeBindingMode: Immediate|volumeBindingMode: WaitForFirstConsumer|g' /opt/course/capstone/cap13/storageclass.yaml && rm -f /opt/course/capstone/cap13/storageclass.yaml.bak
sed -i.bak 's|serviceName: wrong-headless|serviceName: postgres-hl|g' /opt/course/capstone/cap13/statefulset.yaml && rm -f /opt/course/capstone/cap13/statefulset.yaml.bak
sed -i.bak 's|ReadOnlyMany|ReadWriteOnce|g' /opt/course/capstone/cap13/statefulset.yaml && rm -f /opt/course/capstone/cap13/statefulset.yaml.bak
sed -i.bak 's|storageClassName: old-hdd|storageClassName: {{.sc}}|g' /opt/course/capstone/cap13/statefulset.yaml && rm -f /opt/course/capstone/cap13/statefulset.yaml.bak

# 3. Verify updated manifests
grep -n . /opt/course/capstone/cap13/*
```

**Root cause & fix:** Wrong StorageClass (`old-hdd`), read-only access mode, wrong headless service name, and destructive `Delete` reclaim policy prevented safe database scheduling and persistence.
