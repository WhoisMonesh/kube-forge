```bash
# 1. Diagnose all staged incident files
ls -la /opt/course/capstone/cap16 && head -n 60 /opt/course/capstone/cap16/cronjob.yaml

# 2. Apply surgical in-place fixes
sed -i.bak 's|"\* \* \* \* \*"|"{{.schedule}}"|g' /opt/course/capstone/cap16/cronjob.yaml && rm -f /opt/course/capstone/cap16/cronjob.yaml.bak
sed -i.bak 's|concurrencyPolicy: Allow|concurrencyPolicy: Forbid|g' /opt/course/capstone/cap16/cronjob.yaml && rm -f /opt/course/capstone/cap16/cronjob.yaml.bak
sed -i.bak 's|failedJobsHistoryLimit: 100|failedJobsHistoryLimit: 3|g' /opt/course/capstone/cap16/cronjob.yaml && rm -f /opt/course/capstone/cap16/cronjob.yaml.bak
sed -i.bak 's|successfulJobsHistoryLimit: 50|successfulJobsHistoryLimit: 3|g' /opt/course/capstone/cap16/cronjob.yaml && rm -f /opt/course/capstone/cap16/cronjob.yaml.bak

# 3. Verify updated manifests
grep -n . /opt/course/capstone/cap16/*
```

**Root cause & fix:** Running every minute with `Allow` concurrency spawned overlapping backup jobs and bloated Job history retention.
