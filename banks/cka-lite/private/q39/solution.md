```bash
# 1. Inspect stale placeholder
cat /opt/course/kf-{{.tag}}.txt

# 2. Export live API resources inventory
kubectl api-resources > /opt/course/kf-{{.tag}}.txt

# 3. Verify configmaps entry is present
grep -n "configmaps" /opt/course/kf-{{.tag}}.txt || true
```

**Root cause & fix:** `/opt/course/kf-{{.tag}}.txt` held only a stale comment instead of current API discovery output. Running `kubectl api-resources` captures the live resource list for upgrade compatibility checks.
