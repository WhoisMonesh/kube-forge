```bash
# 1. Diagnose live cluster state
kubectl get networkpolicy deny-all -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl patch networkpolicy deny-all -n {{.namespace}} --type=merge -p '{"spec":{"podSelector":{},"policyTypes":["Ingress","Egress"]}}'

# 3. Verify live outcome
kubectl get networkpolicy deny-all -n {{.namespace}} -o jsonpath='{.spec.policyTypes[*]}{"\n"}'
```

**Root cause & fix:** `NetworkPolicy/deny-all` enforced only `Ingress`, leaving outbound egress unrestricted. Adding `Egress` completes bidirectional default-deny isolation.
