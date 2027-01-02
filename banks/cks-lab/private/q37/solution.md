```bash
# 1. Diagnose live cluster state
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].securityContext}{"\n"}'

# 2. Fix live resource directly
kubectl delete pod {{.pod}} -n {{.namespace}} --ignore-not-found --grace-period=0 --force
printf '%s\n' '{"apiVersion":"v1","kind":"Pod","metadata":{"name":"{{.pod}}","namespace":"{{.namespace}}"},"spec":{"containers":[{"name":"app","image":"busybox:1.37","command":["sh","-c","sleep 3600"],"securityContext":{"allowPrivilegeEscalation":false},"resources":{"requests":{"cpu":"10m","memory":"16Mi"},"limits":{"memory":"32Mi"}}}]}}' | kubectl apply -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].securityContext.allowPrivilegeEscalation}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` left `allowPrivilegeEscalation: true`, allowing setuid elevation. Setting it to `false` enforces `no_new_privs`.
