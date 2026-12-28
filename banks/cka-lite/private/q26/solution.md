```bash
# 1. Inspect stale file
cat /opt/course/kf-{{.tag}}.txt

# 2. Export live cluster node inventory
kubectl get nodes -o wide > /opt/course/kf-{{.tag}}.txt

# 3. Verify output includes Ready status
cat /opt/course/kf-{{.tag}}.txt
```

**Root cause & fix:** `/opt/course/kf-{{.tag}}.txt` held a stale placeholder instead of current node readiness data. Writing `kubectl get nodes -o wide` produces an accurate pre-maintenance inventory.
