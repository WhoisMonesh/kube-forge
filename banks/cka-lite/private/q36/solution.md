```bash
# 1. Diagnose live cluster state
kubectl describe clusterrole {{.sa}}-role

# 2. Fix live resource directly
kubectl patch clusterrole {{.sa}}-role --type=merge -p '{"rules":[{"apiGroups":["apps"],"resources":["deployments"],"verbs":["get","list","watch"]}]}'

# 3. Verify live outcome
kubectl auth can-i list deployments.apps --as=system:serviceaccount:{{.namespace}}:{{.sa}}
kubectl auth can-i delete deployments.apps --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true
```

**Root cause & fix:** `ClusterRole/{{.sa}}-role` granted `delete` on `deployments`. Patching it to read-only `get`, `list`, `watch` satisfies least-privilege auditing.
