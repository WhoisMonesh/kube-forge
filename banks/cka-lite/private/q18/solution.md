```bash
# 1. Diagnose live cluster state
kubectl get deployment {{.dep}} -n {{.namespace}} -o jsonpath='{.spec.strategy}{"\n"}'

# 2. Fix live resource directly
kubectl patch deployment {{.dep}} -n {{.namespace}} --type=merge -p '{"spec":{"strategy":{"type":"RollingUpdate","rollingUpdate":{"maxSurge":1,"maxUnavailable":0}}}}'

# 3. Verify live outcome
kubectl get deployment {{.dep}} -n {{.namespace}} -o jsonpath='{.spec.strategy.type} maxUnavailable={.spec.strategy.rollingUpdate.maxUnavailable}{"\n"}'
```

**Root cause & fix:** `Deployment/{{.dep}}` used `strategy.type: Recreate`, causing full downtime during rollouts. Patching to `RollingUpdate` with `maxSurge: 1` and `maxUnavailable: 0` guarantees zero-downtime updates.
