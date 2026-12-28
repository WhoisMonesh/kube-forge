```bash
# 1. Confirm current delete privilege on secrets
kubectl auth can-i delete secrets -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true

# 2. Remove delete verb in place and re-apply
sed -i.bak 's/, "delete"//' /opt/course/cks-q23-ci-secrets.yaml && rm -f /opt/course/cks-q23-ci-secrets.yaml.bak
kubectl apply -f /opt/course/cks-q23-ci-secrets.yaml

# 3. Verify least-privilege secret permissions
kubectl auth can-i get secrets -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}}
kubectl auth can-i delete secrets -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true
```

**Root cause & fix:** Allowing CI jobs to `delete` Secrets risks outages or tampering. Removing `delete` while keeping `get`/`list` restores least-privilege access.
