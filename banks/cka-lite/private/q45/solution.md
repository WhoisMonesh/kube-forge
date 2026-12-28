```bash
# 1. Inspect current externalName target
kubectl get svc {{.svc}} -n {{.namespace}} -o jsonpath='{.spec.externalName}{"\n"}'

# 2. Update externalName target in place and re-apply
sed -i.bak 's/legacy.invalid.example/{{.target}}/' /opt/course/cka-q45-ext.yaml && rm -f /opt/course/cka-q45-ext.yaml.bak
kubectl apply -f /opt/course/cka-q45-ext.yaml

# 3. Verify updated DNS alias
kubectl get svc {{.svc}} -n {{.namespace}} -o jsonpath='{.spec.externalName}{"\n"}'
```

**Root cause & fix:** `Service/{{.svc}}` still pointed at `legacy.invalid.example`. Updating `spec.externalName` to `{{.target}}` redirects in-cluster DNS CNAME resolution to the active database endpoint.
