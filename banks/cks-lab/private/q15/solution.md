```bash
# 1. Inspect current egress CIDR
kubectl get networkpolicy egress-internal-only -n {{.namespace}} -o jsonpath='{.spec.egress[0].to[0].ipBlock.cidr}{"\n"}'

# 2. Restrict egress CIDR to 10.0.0.0/8 and re-apply
sed -i.bak 's|0.0.0.0/0|10.0.0.0/8|' /opt/course/cks-q15-egress-cidr.yaml && rm -f /opt/course/cks-q15-egress-cidr.yaml.bak
kubectl apply -f /opt/course/cks-q15-egress-cidr.yaml

# 3. Verify restricted egress rule
kubectl get networkpolicy egress-internal-only -n {{.namespace}} -o jsonpath='{.spec.egress[0].to[0].ipBlock.cidr}{"\n"}'
```

**Root cause & fix:** Allowing `0.0.0.0/0` defeated egress isolation and permitted arbitrary external connections. Tightening `ipBlock.cidr` to `10.0.0.0/8` blocks public egress while keeping internal routing working.
