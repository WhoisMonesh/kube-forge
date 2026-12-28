```bash
# 1. Confirm current unintended access to secrets
kubectl auth can-i get secrets -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true

# 2. Remove secrets from the Role manifest and re-apply
sed -i.bak 's/"configmaps", "secrets"/"configmaps"/' /opt/course/cks-q05-rbac.yaml && rm -f /opt/course/cks-q05-rbac.yaml.bak
kubectl apply -f /opt/course/cks-q05-rbac.yaml

# 3. Verify least-privilege access
kubectl auth can-i get configmaps -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}}
kubectl auth can-i get secrets -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true
```

**Root cause & fix:** `Role/{{.role}}` bundled `secrets` with `configmaps`, granting unnecessary credential access. Removing `secrets` preserves ConfigMap reads while denying Secret reads.
