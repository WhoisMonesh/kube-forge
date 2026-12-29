```bash
# 1. Diagnose live cluster state
kubectl get svc {{.svc}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl patch service {{.svc}} -n {{.namespace}} --type=merge -p '{"spec":{"ports":[{"name":"http","port":{{.port}},"targetPort":"http"}]}}'

# 3. Verify live outcome
kubectl get svc {{.svc}} -n {{.namespace}} -o jsonpath='{.spec.ports[0].port}->{.spec.ports[0].targetPort}{"\n"}'
```

**Root cause & fix:** `Service/{{.svc}}` exposed port `9090` forwarding to numeric port `8081` instead of the named container port `http`. Patching the Service port mapping restores backend routing.
