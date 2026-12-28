```bash
# 1. Inspect current Service clusterIP
kubectl get svc {{.svc}} -n {{.namespace}} -o jsonpath='{.spec.clusterIP}{"\n"}'

# 2. Add clusterIP: None in place and recreate the immutable Service
sed -i.bak 's/type: ClusterIP/clusterIP: None/' /opt/course/cka-q44-headless.yaml && rm -f /opt/course/cka-q44-headless.yaml.bak
kubectl replace --force -f /opt/course/cka-q44-headless.yaml

# 3. Verify headless configuration
kubectl get svc {{.svc}} -n {{.namespace}} -o jsonpath='{.spec.clusterIP}{"\n"}'
```

**Root cause & fix:** `Service/{{.svc}}` allocated a virtual ClusterIP, preventing clients from discovering individual database pod IPs via DNS. Setting `clusterIP: None` and replacing the Service makes it headless.
