```bash
# 1. Inspect current Role rules and effective permissions
kubectl describe role {{.role}} -n {{.namespace}}
kubectl auth can-i delete pods -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true
kubectl auth can-i get pods --subresource=log -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true

# 2. Patch Role live to remove delete and grant read-only pods + pods/log access
kubectl patch role {{.role}} -n {{.namespace}} --type=merge -p '{"rules":[{"apiGroups":[""],"resources":["pods"],"verbs":["get","list","watch"]},{"apiGroups":[""],"resources":["pods/log"],"verbs":["get"]}]}'

# 3. Verify positive and negative RBAC decisions
kubectl auth can-i list pods -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}}
kubectl auth can-i get pods --subresource=log -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}}
kubectl auth can-i delete pods -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true
kubectl auth can-i get secrets -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true
```

**Root cause & fix:** `Role/{{.role}}` allowed destructive `delete` on `pods` and lacked `get` on `pods/log`. Patching the live Role rules to `pods` (`get`, `list`, `watch`) and `pods/log` (`get`) enforces least-privilege CI inspection while blocking deletion and Secret access.
