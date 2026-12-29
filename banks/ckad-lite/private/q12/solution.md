```bash
# 1. Diagnose live cluster state
kubectl get deployment {{.deploy}} -n {{.namespace}} -o jsonpath='{.spec.strategy}{"\n"}'

# 2. Fix live resource directly
kubectl patch deployment {{.deploy}} -n {{.namespace}} --type=merge -p '{"spec":{"strategy":{"type":"RollingUpdate","rollingUpdate":{"maxSurge":"25%","maxUnavailable":0}}}}'

# 3. Verify live outcome
kubectl get deployment {{.deploy}} -n {{.namespace}} -o jsonpath='{.spec.strategy.rollingUpdate.maxUnavailable}{"\n"}'
```

**Root cause & fix:** `Deployment/{{.deploy}}` allowed `maxUnavailable: 100%`, causing complete outages on rollout. Patching `maxUnavailable` to `0` enforces zero-downtime updates.
