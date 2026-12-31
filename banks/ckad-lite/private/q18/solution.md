```bash
# 1. Diagnose: the new Pod waits for the volume, the old Pod waits for the new one
kubectl get pods -n {{.namespace}}
kubectl get events -n {{.namespace}} --sort-by=.lastTimestamp
kubectl get pvc {{.deploy}}-data -n {{.namespace}} -o jsonpath='{.spec.accessModes[0]}{"\n"}'
kubectl get deployment {{.deploy}} -n {{.namespace}} -o jsonpath='{.spec.strategy}{"\n"}'

# 2. Stop the old Pod first (rollingUpdate must be cleared when the type is Recreate)
kubectl patch deployment {{.deploy}} -n {{.namespace}} --type=merge -p '{"spec":{"strategy":{"type":"Recreate","rollingUpdate":null}}}'

# 3. Verify live outcome
kubectl rollout status deployment/{{.deploy}} -n {{.namespace}} --timeout=90s
kubectl exec -n {{.namespace}} deploy/{{.deploy}} -- cat /data/ledger.log
```

**Root cause & fix:** `maxUnavailable: 0` keeps the `v1` Pod until `v2` is ready, but `ReadWriteOncePod` lets only one Pod in the cluster use the claim, so `v2` could never be scheduled. Neither side could move first. `strategy.type: Recreate` stops the old Pod, which frees the volume for the new one. Deleting the old Pod by hand would unblock this release only, and the next one would hang again.
