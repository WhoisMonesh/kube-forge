```bash
# 1. Diagnose live cluster state
kubectl describe clusterrole {{.crole}}
kubectl auth can-i list nodes --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true

# 2. Fix live resource directly
kubectl patch clusterrole {{.crole}} --type=merge -p '{"rules":[{"apiGroups":[""],"resources":["nodes"],"verbs":["get","list","watch"]}]}'

# 3. Verify live outcome
kubectl auth can-i list nodes --as=system:serviceaccount:{{.namespace}}:{{.sa}}
kubectl auth can-i delete nodes --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true
```

**Root cause & fix:** `ClusterRole/{{.crole}}` granted access to `namespaces` instead of `nodes`. Patching the ClusterRole rules to read-only `nodes` verbs enables node inspection while blocking deletion.
