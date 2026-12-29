```bash
# 1. Diagnose live cluster state
kubectl get networkpolicy dns-only-egress -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl patch networkpolicy dns-only-egress -n {{.namespace}} --type=merge -p '{"spec":{"podSelector":{},"policyTypes":["Egress"],"egress":[{"ports":[{"protocol":"UDP","port":53},{"protocol":"TCP","port":53}]}]}}'

# 3. Verify live outcome
kubectl get networkpolicy dns-only-egress -n {{.namespace}} -o jsonpath='{.spec.egress[0].ports[0].port}{"\n"}'
```

**Root cause & fix:** `NetworkPolicy/dns-only-egress` allowed port `443` instead of DNS port `53`. Patching egress rules to port `53` limits outbound traffic to DNS.
