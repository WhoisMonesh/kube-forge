```bash
# 1. Confirm current excessive verb
kubectl auth can-i delete configmaps -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true

# 2. Remove delete from the Role manifest and re-apply
sed -i.bak 's/, "delete"//' /opt/course/cka-q31-cm-rbac.yaml && rm -f /opt/course/cka-q31-cm-rbac.yaml.bak
kubectl apply -f /opt/course/cka-q31-cm-rbac.yaml

# 3. Verify create allowed and delete denied
kubectl auth can-i create configmaps -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}}
kubectl auth can-i delete configmaps -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true
```

**Root cause & fix:** `Role/{{.sa}}-role` granted `delete` alongside `create` and `update` on `configmaps`. Removing `delete` in `/opt/course/cka-q31-cm-rbac.yaml` and re-applying prevents accidental deletion of shared configuration.
