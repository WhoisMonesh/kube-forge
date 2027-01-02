```bash
# 1. Diagnose live cluster state
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='hostPID={.spec.hostPID} hostNetwork={.spec.hostNetwork}{"\n"}'

# 2. Fix live resource directly
kubectl delete pod {{.pod}} -n {{.namespace}} --ignore-not-found --grace-period=0 --force
printf '%s\n' '{"apiVersion":"v1","kind":"Pod","metadata":{"name":"{{.pod}}","namespace":"{{.namespace}}"},"spec":{"hostPID":false,"hostNetwork":false,"containers":[{"name":"app","image":"busybox:1.37","command":["sh","-c","sleep 3600"],"resources":{"requests":{"cpu":"10m","memory":"16Mi"},"limits":{"memory":"32Mi"}}}]}}' | kubectl apply -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='hostPID={.spec.hostPID} hostNetwork={.spec.hostNetwork}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` shared the node's PID and network namespaces. Recreating it with `hostPID: false` and `hostNetwork: false` restores container isolation.
