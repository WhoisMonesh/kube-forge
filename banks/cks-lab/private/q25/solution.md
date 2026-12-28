```bash
# 1. Confirm current exec access
kubectl auth can-i create pods/exec -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true

# 2. Strip pods/exec from the Role manifest and re-apply
sed -i.bak 's/, "pods\/exec"//' /opt/course/cks-q25-exec-rbac.yaml && rm -f /opt/course/cks-q25-exec-rbac.yaml.bak
kubectl apply -f /opt/course/cks-q25-exec-rbac.yaml

# 3. Verify pods/exec is revoked
kubectl auth can-i create pods/exec -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true
```

**Root cause & fix:** Allowing `create` on `pods/exec` gives interactive shell access inside running containers. Removing `pods/exec` from `Role/{{.sa}}-role` eliminates that lateral-movement risk.
