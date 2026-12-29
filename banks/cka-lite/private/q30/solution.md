```bash
# 1. Diagnose live cluster state
kubectl describe role {{.sa}}-role -n {{.namespace}}

# 2. Fix live resource directly
kubectl patch role {{.sa}}-role -n {{.namespace}} --type=merge -p '{"rules":[{"apiGroups":[""],"resources":["secrets"],"verbs":["get"]}]}'

# 3. Verify live outcome
kubectl auth can-i get secrets -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}}
kubectl auth can-i delete secrets -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true
```

**Root cause & fix:** `Role/{{.sa}}-role` granted excessive verbs on `secrets`. Patching its verbs to `["get"]` enforces read-only Secret access.
