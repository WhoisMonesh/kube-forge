```bash
# 1. Diagnose live cluster state
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].env[0]}{"\n"}'

# 2. Fix live resource directly
kubectl delete pod {{.pod}} -n {{.namespace}} --ignore-not-found --grace-period=0 --force
printf '%s\n' '{"apiVersion":"v1","kind":"Pod","metadata":{"name":"{{.pod}}","namespace":"{{.namespace}}"},"spec":{"containers":[{"name":"db-client","image":"busybox:1.37","command":["sh","-c","sleep 3600"],"env":[{"name":"DB_PASSWORD","valueFrom":{"secretKeyRef":{"name":"{{.secret}}","key":"DB_PASSWORD"}}}],"resources":{"requests":{"cpu":"10m","memory":"16Mi"},"limits":{"memory":"32Mi"}}}]}}' | kubectl apply -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].env[0].valueFrom.secretKeyRef.name}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` hardcoded `DB_PASSWORD` in plaintext inside the pod spec. Replacing it with `secretKeyRef` referencing `Secret/{{.secret}}` eliminates plaintext exposure.
