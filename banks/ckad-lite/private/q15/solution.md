```bash
# 1. Diagnose live cluster state
kubectl get svc {{.svc}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl delete service {{.svc}} -n {{.namespace}} --ignore-not-found
printf '%s\n' '{"apiVersion":"v1","kind":"Service","metadata":{"name":"{{.svc}}","namespace":"{{.namespace}}","labels":{"app.kubernetes.io/component":"database"}},"spec":{"selector":{"app":"db"},"ports":[{"name":"postgres","port":5432,"targetPort":5432}],"clusterIP":"None"}}' | kubectl apply -f -

# 3. Verify live outcome
kubectl get svc {{.svc}} -n {{.namespace}} -o jsonpath='{.spec.clusterIP}{"\n"}'
```

**Root cause & fix:** `Service/{{.svc}}` allocated a virtual ClusterIP. Because `clusterIP` is immutable, recreating it with `clusterIP: None` turns it into a headless Service for stateful DNS discovery.
