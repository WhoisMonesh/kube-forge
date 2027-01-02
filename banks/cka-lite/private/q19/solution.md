```bash
# 1. Inspect pod status, command, and Secret references
kubectl describe pod {{.pod}} -n {{.namespace}}
kubectl get secrets -n {{.namespace}}

# 2. Replace Pod with fixed entrypoint and valid secretKeyRef
kubectl delete pod {{.pod}} -n {{.namespace}} --ignore-not-found --grace-period=0 --force
printf '%s\n' '{"apiVersion":"v1","kind":"Pod","metadata":{"name":"{{.pod}}","namespace":"{{.namespace}}","labels":{"app":"{{.pod}}"}},"spec":{"containers":[{"name":"worker","image":"busybox:1.37","command":["/bin/sh","-c","sleep 3600"],"env":[{"name":"DB_TOKEN","valueFrom":{"secretKeyRef":{"name":"db-creds","key":"TOKEN"}}}],"resources":{"requests":{"cpu":"10m","memory":"16Mi"},"limits":{"memory":"64Mi"}}}]}}' | kubectl apply -f -

# 3. Verify Running phase, command, and secretKeyRef
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='phase={.status.phase} cmd={.spec.containers[0].command[0]} secret={.spec.containers[0].env[0].valueFrom.secretKeyRef.name}{"\n"}'
```

**Root cause & fix:** Dual startup fault: `Pod/{{.pod}}` executed `/bin/nonexistent_cmd` and referenced retired Secret `db-creds-stale` instead of `db-creds`. Fixing both fields in the replaced Pod restores `Running` status.
