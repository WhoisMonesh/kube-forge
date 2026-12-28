```bash
# 1. Inspect effective RBAC on deployments.apps
kubectl auth can-i delete deployments.apps --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true

# 2. Restrict ClusterRole to read-only and re-apply
sed -i.bak 's/"get", "list", "delete"/"get", "list", "watch"/' /opt/course/cka-q36-dep-rbac.yaml && rm -f /opt/course/cka-q36-dep-rbac.yaml.bak
kubectl apply -f /opt/course/cka-q36-dep-rbac.yaml

# 3. Verify read-only access
kubectl auth can-i list deployments.apps --as=system:serviceaccount:{{.namespace}}:{{.sa}}
kubectl auth can-i delete deployments.apps --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true
```

**Root cause & fix:** `ClusterRole/{{.sa}}-role` granted `delete` on `deployments.apps`. Replacing `delete` with `watch` in `/opt/course/cka-q36-dep-rbac.yaml` and re-applying enforces read-only cluster visibility.
