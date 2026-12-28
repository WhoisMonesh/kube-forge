```bash
# 1. Inspect stale audit file
cat /opt/course/kf-rbac-{{.tag}}.txt

# 2. Export live ClusterRoleBindings inventory
kubectl get clusterrolebindings -o wide > /opt/course/kf-rbac-{{.tag}}.txt

# 3. Verify cluster-admin entry is listed
grep -n "cluster-admin" /opt/course/kf-rbac-{{.tag}}.txt || true
```

**Root cause & fix:** `/opt/course/kf-rbac-{{.tag}}.txt` contained only a stale placeholder. Exporting live `clusterrolebindings` gives auditors an accurate snapshot of privileged bindings.
