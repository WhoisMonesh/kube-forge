```bash
# 1. Diagnose live cluster state
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].securityContext.capabilities}{"\n"}'

# 2. Fix live resource directly
kubectl delete pod {{.pod}} -n {{.namespace}} --ignore-not-found --grace-period=0 --force
printf '%s\n' '{"apiVersion":"v1","kind":"Pod","metadata":{"name":"{{.pod}}","namespace":"{{.namespace}}"},"spec":{"containers":[{"name":"web","image":"busybox:1.37","command":["sh","-c","sleep 3600"],"securityContext":{"capabilities":{"drop":["ALL"],"add":["NET_BIND_SERVICE"]}},"resources":{"requests":{"cpu":"10m","memory":"16Mi"},"limits":{"memory":"32Mi"}}}]}}' | kubectl apply -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].securityContext.capabilities}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` dropped only `NET_RAW` and added dangerous `SYS_ADMIN`. Dropping `ALL` and adding only `NET_BIND_SERVICE` adheres to least privilege.
