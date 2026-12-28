```bash
# 1. Inspect current Role permissions
kubectl auth can-i delete secrets -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true

# 2. Restrict Role verbs to read-only and re-apply
sed -i.bak 's/"get", "list", "delete"/"get", "list"/' /opt/course/cka-q30-secret-rbac.yaml && rm -f /opt/course/cka-q30-secret-rbac.yaml.bak
kubectl apply -f /opt/course/cka-q30-secret-rbac.yaml

# 3. Verify effective permissions
kubectl auth can-i get secrets -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}}
kubectl auth can-i delete secrets -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true
```

**Root cause & fix:** `Role/{{.sa}}-role` included `delete` on `secrets`. Stripping `delete` in `/opt/course/cka-q30-secret-rbac.yaml` and re-applying enforces read-only secret access.
