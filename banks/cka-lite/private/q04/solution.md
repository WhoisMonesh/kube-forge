```bash
# 1. Inspect current ClusterRole rules and test access
kubectl describe clusterrole {{.crole}}
kubectl auth can-i list nodes --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true

# 2. Update the ClusterRole resource list in place and re-apply
sed -i.bak 's/resources: \["namespaces"\]/resources: ["nodes"]/' /opt/course/cka-q04-node-rbac.yaml && rm -f /opt/course/cka-q04-node-rbac.yaml.bak
kubectl apply -f /opt/course/cka-q04-node-rbac.yaml

# 3. Verify read access is allowed and delete stays denied
kubectl auth can-i list nodes --as=system:serviceaccount:{{.namespace}}:{{.sa}}
kubectl auth can-i delete nodes --as=system:serviceaccount:{{.namespace}}:{{.sa}} || true
```

**Root cause & fix:** `ClusterRole/{{.crole}}` listed `namespaces` instead of `nodes`, causing the monitoring agent to hit RBAC `Forbidden` errors. Changing the resource to `nodes` in `/opt/course/cka-q04-node-rbac.yaml` and re-applying grants the required read-only cluster visibility.
