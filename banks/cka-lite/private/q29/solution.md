```bash
# 1. Check effective RBAC permissions
kubectl auth can-i delete persistentvolumes --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true

# 2. Remove delete verb in place and re-apply ClusterRole
sed -i.bak 's/"get", "list", "delete"/"get", "list", "watch"/' /opt/course/cka-q29-pv-rbac.yaml && rm -f /opt/course/cka-q29-pv-rbac.yaml.bak
kubectl apply -f /opt/course/cka-q29-pv-rbac.yaml

# 3. Verify read allowed and delete denied
kubectl auth can-i list persistentvolumes --as=system:serviceaccount:{{.namespace}}:{{.sa}}
kubectl auth can-i delete persistentvolumes --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true
```

**Root cause & fix:** `ClusterRole/{{.sa}}-role` granted `delete` on `persistentvolumes`, violating read-only audit requirements. Removing `delete` in `/opt/course/cka-q29-pv-rbac.yaml` and re-applying locks the role to read-only inspection.
