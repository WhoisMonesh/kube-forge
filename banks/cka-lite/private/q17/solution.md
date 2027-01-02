```bash
# 1. Inspect Service selector, targetPort, Endpoints, and backend pod labels/ports
kubectl get svc {{.svc}} -n {{.namespace}} -o yaml
kubectl get endpoints {{.svc}} -n {{.namespace}}
kubectl get pods -n {{.namespace}} --show-labels

# 2. Patch both selector and targetPort live
kubectl patch svc {{.svc}} -n {{.namespace}} --type=merge -p '{"spec":{"selector":{"app":"api-app"},"ports":[{"name":"http","port":80,"targetPort":8080}]}}'

# 3. Verify endpoints populate and targetPort matches 8080
kubectl get endpoints {{.svc}} -n {{.namespace}}
kubectl get svc {{.svc}} -n {{.namespace}} -o jsonpath='{.spec.selector.app} targetPort={.spec.ports[0].targetPort}{"\n"}'
```

**Root cause & fix:** Dual Service fault: `Service/{{.svc}}` selected `app: api-typo` instead of `app: api-app` (leaving zero endpoints) and forwarded to `targetPort: 80` while `nginx` listens on `8080`. Fixing both fields restores live routing.
