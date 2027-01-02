```bash
# 1. Diagnose live cluster state
kubectl describe role {{.sa}}-role -n {{.namespace}}

# 2. Fix live resource directly
kubectl patch role {{.sa}}-role -n {{.namespace}} --type=merge -p '{"rules":[{"apiGroups":[""],"resources":["pods"],"verbs":["get","list"]}]}'

# 3. Verify live outcome
kubectl auth can-i create pods --subresource=exec -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true
```

**Root cause & fix:** `Role/{{.sa}}-role` allowed `pods/exec`. Removing that subresource revokes interactive shell access.
