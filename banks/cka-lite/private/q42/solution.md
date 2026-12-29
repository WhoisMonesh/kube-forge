```bash
# 1. Diagnose live cluster state
kubectl get svc {{.svc}} -n {{.namespace}} -o yaml
kubectl get endpoints {{.svc}} -n {{.namespace}}

# 2. Fix live resource directly
kubectl patch service {{.svc}} -n {{.namespace}} --type=merge -p '{"spec":{"type":"ClusterIP","selector":{"app":"cip-app"}}}'

# 3. Verify live outcome
kubectl get endpoints {{.svc}} -n {{.namespace}}
```

**Root cause & fix:** `Service/{{.svc}}` selected `app: cip-wrong` instead of Deployment label `app: cip-app`. Patching the selector live restores endpoint population.
