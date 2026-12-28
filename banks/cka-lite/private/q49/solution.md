```bash
# 1. Inspect staged HTTPRoute
cat /opt/course/cka-q49-route-prefix.yaml

# 2. Update parent Gateway and path prefix in place
sed -i.bak   -e 's/old-gw/forge-gw/'   -e 's|/deprecated|{{.path}}|'   /opt/course/cka-q49-route-prefix.yaml && rm -f /opt/course/cka-q49-route-prefix.yaml.bak
kubectl apply -f /opt/course/cka-q49-route-prefix.yaml

# 3. Verify HTTPRoute configuration
kubectl get httproute {{.route}} -n {{.namespace}} -o jsonpath='{.spec.parentRefs[0].name} {.spec.rules[0].matches[0].path.value}{"\n"}'
```

**Root cause & fix:** `HTTPRoute/{{.route}}` pointed to `old-gw` and `/deprecated`. Updating both values to `forge-gw` and `{{.path}}` cuts traffic over to the active API prefix.
