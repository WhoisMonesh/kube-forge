```bash
# 1. Inspect current rollout strategy
kubectl get deployment {{.dep}} -n {{.namespace}} -o jsonpath='{.spec.strategy}{"\n"}'

# 2. Switch strategy from Recreate to RollingUpdate with zero unavailability
python3 -c '
p="/opt/course/cka-q18-strategy.yaml"
t=open(p).read().replace("type: Recreate", "type: RollingUpdate\n    rollingUpdate:\n      maxSurge: 1\n      maxUnavailable: 0")
open(p,"w").write(t)
'
kubectl apply -f /opt/course/cka-q18-strategy.yaml

# 3. Verify rollout strategy
kubectl get deployment {{.dep}} -n {{.namespace}} -o jsonpath='{.spec.strategy.type} maxUnavailable={.spec.strategy.rollingUpdate.maxUnavailable}{"\n"}'
```

**Root cause & fix:** `Deployment/{{.dep}}` used `strategy.type: Recreate`, which tears down all pods at once during updates. Switching to `RollingUpdate` with `maxSurge: 1` and `maxUnavailable: 0` eliminates release downtime.
