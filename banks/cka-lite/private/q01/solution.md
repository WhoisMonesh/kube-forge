```bash
# 1. Diagnose current Role permissions and effective RBAC
kubectl describe role {{.role}} -n {{.namespace}}
kubectl auth can-i delete pods -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true

# 2. Surgically remove the destructive verb and re-apply the staged manifest
sed -i.bak 's/"get", "list", "delete"/"get", "list", "watch"/' /opt/course/cka-q01-rbac.yaml && rm -f /opt/course/cka-q01-rbac.yaml.bak
kubectl apply -f /opt/course/cka-q01-rbac.yaml

# 3. Verify least-privilege access
kubectl auth can-i list pods -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}}
kubectl auth can-i delete pods -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true
```

**Root cause & fix:** `Role/{{.role}}` granted `delete` on `pods`, violating least privilege for a read-only CI identity. Removing `delete` (replacing with `watch`) in `/opt/course/cka-q01-rbac.yaml` and re-applying restores read-only pod inspection while blocking pod deletion.
