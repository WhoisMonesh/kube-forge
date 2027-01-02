```bash
# 1. Inspect allow-metrics policy
kubectl get networkpolicy allow-metrics -n {{.namespace}} -o yaml

# 2. Patch allow-metrics to expose only TCP port 9090 from monitoring namespace
kubectl patch networkpolicy allow-metrics -n {{.namespace}} --type=merge -p '{"spec":{"podSelector":{},"policyTypes":["Ingress"],"ingress":[{"from":[{"namespaceSelector":{"matchLabels":{"name":"monitoring"}}}],"ports":[{"protocol":"TCP","port":9090}]}]}}'

# 3. Verify port and namespace selector
kubectl get networkpolicy allow-metrics -n {{.namespace}} -o jsonpath='ns={.spec.ingress[0].from[0].namespaceSelector.matchLabels.name} port={.spec.ingress[0].ports[0].port}{"\n"}'
```

**Root cause & fix:** `NetworkPolicy/allow-metrics` opened application port `8080` instead of metrics port `9090`. Patching the ingress port restricts Prometheus scraping strictly to port `9090` while leaving `default-deny-ingress` enforced.
