```bash
# 1. Diagnose live cluster state
kubectl get pod {{.pod}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl delete pod {{.pod}} -n {{.namespace}} --ignore-not-found --grace-period=0 --force
printf '%s\n' '{"apiVersion":"v1","kind":"Pod","metadata":{"name":"{{.pod}}","namespace":"{{.namespace}}","labels":{"app":"{{.pod}}"}},"spec":{"containers":[{"name":"worker","image":"busybox:1.37","command":["sh","-c","sleep 3600"],"securityContext":{"readOnlyRootFilesystem":true},"volumeMounts":[{"name":"cache","mountPath":"/tmp"}],"resources":{"requests":{"cpu":"10m","memory":"16Mi"},"limits":{"memory":"32Mi"}}}],"volumes":[{"name":"cache","emptyDir":{"sizeLimit":"32Mi"}}]}}' | kubectl apply -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].securityContext.readOnlyRootFilesystem} {.spec.containers[0].volumeMounts[0].mountPath}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` had `readOnlyRootFilesystem: false` and mounted its scratch volume at `/var/wrong-cache`. Hardening the root filesystem to read-only while mounting writable cache at `/tmp` resolves both security and runtime failures.
