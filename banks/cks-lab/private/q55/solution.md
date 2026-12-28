```bash
# 1. Inspect stale file
cat /opt/course/kf-inv-{{.tag}}.txt

# 2. Export live namespace inventory with labels
kubectl get namespaces --show-labels > /opt/course/kf-inv-{{.tag}}.txt

# 3. Verify kube-system is listed
grep -n "kube-system" /opt/course/kf-inv-{{.tag}}.txt || true
```

**Root cause & fix:** `/opt/course/kf-inv-{{.tag}}.txt` held only a placeholder comment. Exporting live namespaces with labels gives auditors accurate visibility into Pod Security Admission coverage.
