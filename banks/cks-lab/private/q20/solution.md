```bash
# 1. Inspect excessive ConfigMap delete access
kubectl auth can-i delete configmaps -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true

# 2. Remove delete verb in place and re-apply
sed -i.bak 's/, "delete"//' /opt/course/cks-q20-cm-ro.yaml && rm -f /opt/course/cks-q20-cm-ro.yaml.bak
kubectl apply -f /opt/course/cks-q20-cm-ro.yaml

# 3. Verify read allowed and delete denied
kubectl auth can-i get configmaps -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}}
kubectl auth can-i delete configmaps -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true
```

**Root cause & fix:** `Role/{{.sa}}-role` granted `delete` on `configmaps` unnecessarily. Dropping `delete` restores least-privilege read-only access.
