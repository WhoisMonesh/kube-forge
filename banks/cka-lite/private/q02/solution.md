```bash
# 1. Inspect the drifted HTTPRoute manifest and live resource
cat /opt/course/cka-q02-httproute.yaml
kubectl get svc {{.service}} -n {{.namespace}}

# 2. Surgically update parentRef, backend service name, and backend port
sed -i.bak   -e 's/legacy-gw/forge-gw/'   -e 's/wrong-backend/{{.service}}/'   -e 's/port: 9999/port: {{.port}}/'   /opt/course/cka-q02-httproute.yaml && rm -f /opt/course/cka-q02-httproute.yaml.bak
kubectl apply -f /opt/course/cka-q02-httproute.yaml

# 3. Verify HTTPRoute fields
kubectl get httproute {{.routeName}} -n {{.namespace}} -o jsonpath='{.spec.parentRefs[0].name} -> {.spec.rules[0].backendRefs[0].name}:{.spec.rules[0].backendRefs[0].port}{"\n"}'
```

**Root cause & fix:** `HTTPRoute/{{.routeName}}` referenced a deprecated parent Gateway (`legacy-gw`) and a placeholder backend (`wrong-backend:9999`). Updating `parentRefs` and `backendRefs` in place and re-applying attaches the route to `forge-gw` and forwards traffic to `{{.service}}:{{.port}}`.
