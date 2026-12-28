```bash
# 1. Inspect current allowed ingress port
kubectl get networkpolicy allow-metrics-scrape -n {{.namespace}} -o jsonpath='{.spec.ingress[0].ports[0].port}{"\n"}'

# 2. Update ingress port to 9090 and re-apply
sed -i.bak 's/port: 8080/port: 9090/' /opt/course/cks-q14-metrics-np.yaml && rm -f /opt/course/cks-q14-metrics-np.yaml.bak
kubectl apply -f /opt/course/cks-q14-metrics-np.yaml

# 3. Verify updated NetworkPolicy
kubectl get networkpolicy allow-metrics-scrape -n {{.namespace}} -o jsonpath='{.spec.ingress[0].ports[0].port}{"\n"}'
```

**Root cause & fix:** Opening port `8080` exposed the wrong service port while blocking Prometheus scrapes on `9090`. Updating the port to `9090` restores secure monitoring access.
