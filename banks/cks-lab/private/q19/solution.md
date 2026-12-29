```bash
# 1. Diagnose live cluster state
kubectl describe clusterrolebinding {{.sa}}-admin-bind
kubectl auth can-i '*' secrets --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true

# 2. Fix live resource directly
kubectl delete clusterrolebinding {{.sa}}-admin-bind

# 3. Verify live outcome
kubectl auth can-i get secrets --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true
```

**Root cause & fix:** `ClusterRoleBinding/{{.sa}}-admin-bind` granted full `cluster-admin` privileges to a workload ServiceAccount. Deleting the binding immediately revokes cluster-wide access.
