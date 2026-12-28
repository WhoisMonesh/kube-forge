```bash
# 1. Inspect staged HTTPRoute
cat /opt/course/cka-q50-route-hdr.yaml

# 2. Switch parent Gateway to forge-gw in place and re-apply
sed -i.bak 's/staging-gw/forge-gw/' /opt/course/cka-q50-route-hdr.yaml && rm -f /opt/course/cka-q50-route-hdr.yaml.bak
kubectl apply -f /opt/course/cka-q50-route-hdr.yaml

# 3. Verify parent Gateway
kubectl get httproute {{.route}} -n {{.namespace}} -o jsonpath='{.spec.parentRefs[0].name}{"\n"}'
```

**Root cause & fix:** `HTTPRoute/{{.route}}` referenced `staging-gw` instead of `forge-gw`, preventing production canary header routing. Updating `parentRefs[0].name` activates the route on the production Gateway.
