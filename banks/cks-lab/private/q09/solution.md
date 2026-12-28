```bash
# 1. Inspect current quarantine policyTypes
kubectl get networkpolicy {{.policy}} -n {{.namespace}} -o jsonpath='{.spec.policyTypes[*]}{"\n"}'

# 2. Add Egress to policyTypes in place and re-apply
python3 -c '
p="/opt/course/cks-q09-quarantine.yaml"
t=open(p).read().replace("    - Ingress\n", "    - Ingress\n    - Egress\n")
open(p,"w").write(t)
'
kubectl apply -f /opt/course/cks-q09-quarantine.yaml

# 3. Verify bidirectional deny
kubectl get networkpolicy {{.policy}} -n {{.namespace}} -o jsonpath='{.spec.policyTypes[*]}{"\n"}'
```

**Root cause & fix:** `NetworkPolicy/{{.policy}}` blocked inbound traffic but left egress open, permitting data exfiltration. Adding `Egress` isolates pods in both directions immediately.
