```bash
# 1. Inspect current Service type
kubectl get svc {{.svc}} -n {{.namespace}} -o jsonpath='{.spec.type}{"\n"}'

# 2. Switch Service type to NodePort and re-apply
sed -i.bak 's/type: ClusterIP/type: NodePort/' /opt/course/cka-q43-nodeport.yaml && rm -f /opt/course/cka-q43-nodeport.yaml.bak
kubectl apply -f /opt/course/cka-q43-nodeport.yaml

# 3. Verify Service type
kubectl get svc {{.svc}} -n {{.namespace}} -o jsonpath='{.spec.type}{"\n"}'
```

**Root cause & fix:** `Service/{{.svc}}` was configured as `ClusterIP`, blocking external access from QA workstations. Switching `spec.type` to `NodePort` exposes the service on cluster nodes.
