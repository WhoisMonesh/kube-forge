```bash
# 1. Inspect exposed HTTPRoute
cat /opt/course/cks-q18-sec-route.yaml

# 2. Restrict Gateway and path to forge-gw and /healthz
sed -i.bak   -e 's/debug-gw/forge-gw/'   -e 's|/admin|/healthz|'   /opt/course/cks-q18-sec-route.yaml && rm -f /opt/course/cks-q18-sec-route.yaml.bak
kubectl apply -f /opt/course/cks-q18-sec-route.yaml

# 3. Verify updated route
kubectl get httproute {{.route}} -n {{.namespace}} -o jsonpath='{.spec.parentRefs[0].name} {.spec.rules[0].matches[0].path.value}{"\n"}'
```

**Root cause & fix:** Leaving `/admin` exposed on `debug-gw` created an unintended administrative attack surface. Pointing the route at `forge-gw` and narrowing its path to `/healthz` restricts external reachability to health probes only.
