```bash
# 1. Inspect current NetworkPolicy policyTypes
kubectl get networkpolicy deny-all -n {{.namespace}} -o jsonpath='{.spec.policyTypes[*]}{"\n"}'

# 2. Add Egress to policyTypes in place and re-apply
python3 -c '
p="/opt/course/cka-q48-deny-all.yaml"
t=open(p).read().replace("    - Ingress\n", "    - Ingress\n    - Egress\n")
open(p,"w").write(t)
'
kubectl apply -f /opt/course/cka-q48-deny-all.yaml

# 3. Verify both directions enforced
kubectl get networkpolicy deny-all -n {{.namespace}} -o jsonpath='{.spec.policyTypes[*]}{"\n"}'
```

**Root cause & fix:** `NetworkPolicy/deny-all` enforced only `Ingress`, allowing unrestricted egress from quarantined pods. Adding `Egress` to `policyTypes` completes bidirectional default-deny isolation.
