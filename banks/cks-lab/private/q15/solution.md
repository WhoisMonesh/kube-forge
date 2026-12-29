```bash
# 1. Diagnose live cluster state
kubectl get networkpolicy egress-internal-only -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl patch networkpolicy egress-internal-only -n {{.namespace}} --type=merge -p '{"spec":{"podSelector":{},"policyTypes":["Egress"],"egress":[{"to":[{"ipBlock":{"cidr":"10.0.0.0/8"}}]}]}}'

# 3. Verify live outcome
kubectl get networkpolicy egress-internal-only -n {{.namespace}} -o jsonpath='{.spec.egress[0].to[0].ipBlock.cidr}{"\n"}'
```

**Root cause & fix:** `NetworkPolicy/egress-internal-only` allowed `0.0.0.0/0` egress. Narrowing `ipBlock.cidr` to `10.0.0.0/8` blocks public exfiltration.
