```bash
# 1. Inspect the drifted NetworkPolicy
kubectl get networkpolicy {{.policy}} -n {{.namespace}} -o yaml

# 2. Switch policyTypes to Ingress default-deny and drop the permissive egress block
sed -i.bak   -e 's/- Egress/- Ingress/'   -e '/^  egress:/d'   -e '/^    - {}/d'   /opt/course/cka-q05-netpol.yaml && rm -f /opt/course/cka-q05-netpol.yaml.bak
kubectl apply -f /opt/course/cka-q05-netpol.yaml

# 3. Verify policyTypes
kubectl get networkpolicy {{.policy}} -n {{.namespace}} -o jsonpath='{.spec.policyTypes[*]}{"\n"}'
```

**Root cause & fix:** `NetworkPolicy/{{.policy}}` declared `policyTypes: [Egress]` with a wildcard allow rule instead of `Ingress` with no ingress rules. Updating `policyTypes` to `Ingress` and stripping the allow rule enforces default-deny inbound traffic for every pod in `{{.namespace}}`.
