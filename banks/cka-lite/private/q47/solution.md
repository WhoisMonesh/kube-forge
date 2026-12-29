```bash
# 1. Diagnose live cluster state
kubectl get networkpolicy default-deny-egress -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl patch networkpolicy default-deny-egress -n {{.namespace}} --type=merge -p '{"spec":{"podSelector":{},"policyTypes":["Egress"]}}'

# 3. Verify live outcome
kubectl get networkpolicy default-deny-egress -n {{.namespace}} -o jsonpath='{.spec.policyTypes[*]}{"\n"}'
```

**Root cause & fix:** `NetworkPolicy/default-deny-egress` enforced `Ingress` instead of `Egress`. Patching `policyTypes` to `["Egress"]` restores default-deny egress.
