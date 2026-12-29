```bash
# 1. Diagnose live cluster state
kubectl get networkpolicy {{.policy}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl patch networkpolicy {{.policy}} -n {{.namespace}} --type=merge -p '{"spec":{"podSelector":{},"policyTypes":["Ingress"],"egress":null}}'

# 3. Verify live outcome
kubectl get networkpolicy {{.policy}} -n {{.namespace}} -o jsonpath='{.spec.policyTypes[*]}{"\n"}'
```

**Root cause & fix:** `NetworkPolicy/{{.policy}}` drifted to `Egress` policyType instead of `Ingress`. Patching `policyTypes` back to `["Ingress"]` and clearing stray egress rules enforces default-deny ingress.
