```bash
# 1. Diagnose live cluster state
kubectl describe role {{.role}} -n {{.namespace}}

# 2. Fix live resource directly
kubectl patch role {{.role}} -n {{.namespace}} --type=merge -p '{"rules":[{"apiGroups":[""],"resources":["configmaps"],"verbs":["get","list"]}]}'

# 3. Verify live outcome
kubectl auth can-i get configmaps -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}}
kubectl auth can-i get secrets -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true
```

**Root cause & fix:** `Role/{{.role}}` exposed `secrets` alongside `configmaps`. Removing `secrets` from the Role preserves config reads while blocking credential access.
