```bash
# 1. Confirm unintended cluster-admin access
kubectl auth can-i delete secrets -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true

# 2. Delete the over-permissive ClusterRoleBinding
kubectl delete clusterrolebinding {{.sa}}-admin-bind

# 3. Verify privilege revocation
kubectl auth can-i delete secrets -n {{.namespace}} --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true
```

**Root cause & fix:** Binding `{{.sa}}` to `cluster-admin` gave the workload full control of every API resource and Secret cluster-wide. Deleting `ClusterRoleBinding/{{.sa}}-admin-bind` immediately revokes those excessive privileges.
