```bash
# 1. Diagnose live cluster state
kubectl get networkpolicy {{.policy}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl patch networkpolicy {{.policy}} -n {{.namespace}} --type=merge -p '{"spec":{"podSelector":{},"policyTypes":["Ingress","Egress"]}}'

# 3. Verify live outcome
kubectl get networkpolicy {{.policy}} -n {{.namespace}} -o jsonpath='{.spec.policyTypes[*]}{"\n"}'
```

**Root cause & fix:** `NetworkPolicy/{{.policy}}` enforced only `Ingress`, leaving exfiltration paths open. Adding `Egress` isolates quarantined pods in both directions.
