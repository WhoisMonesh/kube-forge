```bash
# 1. Inspect current policyTypes
kubectl get networkpolicy default-deny-egress -n {{.namespace}} -o jsonpath='{.spec.policyTypes[*]}{"\n"}'

# 2. Switch policyTypes to Egress and re-apply
sed -i.bak 's/- Ingress/- Egress/' /opt/course/cka-q47-deny-egress.yaml && rm -f /opt/course/cka-q47-deny-egress.yaml.bak
kubectl apply -f /opt/course/cka-q47-deny-egress.yaml

# 3. Verify default-deny egress policy
kubectl get networkpolicy default-deny-egress -n {{.namespace}} -o jsonpath='{.spec.policyTypes[*]}{"\n"}'
```

**Root cause & fix:** `NetworkPolicy/default-deny-egress` blocked `Ingress` instead of `Egress`. Switching `policyTypes` to `Egress` enforces default-deny outbound isolation for all pods in `{{.namespace}}`.
