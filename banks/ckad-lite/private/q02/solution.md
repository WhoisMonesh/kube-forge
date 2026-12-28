### 1. Diagnose / inspect
```bash
kubectl -n {{.namespace}} describe httproute {{.routeName}}
kubectl get gateway -A
```

### 2. Apply surgical fix
```bash
sed -i.bak 's|name: legacy-gw|name: forge-gw|' /opt/course/ckad-q02-{{.routeName}}.yaml && rm -f /opt/course/ckad-q02-{{.routeName}}.yaml.bak
kubectl apply -f /opt/course/ckad-q02-{{.routeName}}.yaml
```

### 3. Verify
```bash
kubectl -n {{.namespace}} get httproute {{.routeName}} -o jsonpath='{.spec.parentRefs[0].name}'
```

**Root cause & fix:** HTTPRoute `{{.routeName}}` pointed at a non-existent parent Gateway (`legacy-gw`). Updating `parentRefs[0].name` to `forge-gw` attaches the route to the active edge Gateway without disturbing the backend Service or Deployment.
