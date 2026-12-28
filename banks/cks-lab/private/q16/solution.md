```bash
# 1. Inspect current allowed egress ports
kubectl get networkpolicy dns-only-egress -n {{.namespace}} -o jsonpath='{.spec.egress[0].ports[*].port}{"\n"}'

# 2. Restrict egress strictly to DNS port 53 and re-apply
sed -i.bak 's/port: 443/port: 53/g' /opt/course/cks-q16-dns-egress.yaml && rm -f /opt/course/cks-q16-dns-egress.yaml.bak
kubectl apply -f /opt/course/cks-q16-dns-egress.yaml

# 3. Verify DNS-only policy
kubectl get networkpolicy dns-only-egress -n {{.namespace}} -o jsonpath='{.spec.egress[0].ports[0].port}{"\n"}'
```

**Root cause & fix:** Allowing port `443` instead of `53` enabled outbound HTTPS exfiltration while breaking DNS resolution. Changing both UDP and TCP rules to port `53` restores DNS-only egress.
