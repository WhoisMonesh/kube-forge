```bash
# 1. Diagnose live cluster state
kubectl get svc {{.svc}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl patch service {{.svc}} -n {{.namespace}} --type=merge -p '{"spec":{"ports":[{"name":"http","port":80,"targetPort":8080}]}}'

# 3. Verify live outcome
kubectl get svc {{.svc}} -n {{.namespace}} -o jsonpath='{.spec.ports[0].targetPort}{"\n"}'
```

**Root cause & fix:** `Service/{{.svc}}` forwarded traffic to dead port `9999` instead of container port `8080`. Patching `targetPort` to `8080` restores connectivity.
