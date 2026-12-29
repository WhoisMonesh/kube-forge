```bash
# 1. Diagnose live cluster state
kubectl describe clusterrole {{.sa}}-role

# 2. Fix live resource directly
kubectl patch clusterrole {{.sa}}-role --type=merge -p '{"rules":[{"apiGroups":[""],"resources":["persistentvolumes"],"verbs":["get","list","watch"]},{"apiGroups":["storage.k8s.io"],"resources":["storageclasses"],"verbs":["get","list","watch"]}]}'

# 3. Verify live outcome
kubectl auth can-i list persistentvolumes --as=system:serviceaccount:{{.namespace}}:{{.sa}}
kubectl auth can-i delete persistentvolumes --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true
```

**Root cause & fix:** `ClusterRole/{{.sa}}-role` granted `delete` on `persistentvolumes`. Patching it to read-only `get`, `list`, `watch` enforces least-privilege storage auditing.
