```bash
# 1. Diagnose live cluster state
kubectl get svc {{.svc}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl patch service {{.svc}} -n {{.namespace}} --type=merge -p '{"spec":{"sessionAffinity":"ClientIP"}}'

# 3. Verify live outcome
kubectl get svc {{.svc}} -n {{.namespace}} -o jsonpath='{.spec.sessionAffinity}{"\n"}'
```

**Root cause & fix:** `Service/{{.svc}}` used `sessionAffinity: None`, scattering stateful client sessions across backends. Patching it to `ClientIP` restores sticky routing.
