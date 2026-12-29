```bash
# 1. Diagnose live cluster state
kubectl describe role {{.sa}}-role -n {{.namespace}}

# 2. Fix live resource directly
kubectl patch role {{.sa}}-role -n {{.namespace}} --type=merge -p '{"rules":[{"apiGroups":[""],"resources":["configmaps"],"verbs":["get","list","create","update"]}]}'

# 3. Verify live outcome
kubectl auth can-i create configmaps -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}}
kubectl auth can-i delete configmaps -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true
```

**Root cause & fix:** `Role/{{.sa}}-role` allowed `delete` on `configmaps`. Patching it to remove `delete` keeps write capability without destructive deletion.
