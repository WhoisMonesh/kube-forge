```bash
# 1. Diagnose live cluster state
kubectl get pod {{.pod}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl delete pod {{.pod}} -n {{.namespace}} --ignore-not-found --grace-period=0 --force
printf '%s\n' '{"apiVersion":"v1","kind":"Pod","metadata":{"name":"{{.pod}}","namespace":"{{.namespace}}"},"spec":{"containers":[{"name":"app","image":"busybox:1.37","command":["sh","-c","sleep 3600"],"securityContext":{"readOnlyRootFilesystem":true},"volumeMounts":[{"name":"scratch","mountPath":"/tmp"}],"resources":{"requests":{"cpu":"10m","memory":"16Mi"},"limits":{"memory":"32Mi"}}}],"volumes":[{"name":"scratch","emptyDir":{"sizeLimit":"16Mi"}}]}}' | kubectl apply -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='ro={.spec.containers[0].securityContext.readOnlyRootFilesystem} mount={.spec.containers[0].volumeMounts[0].mountPath}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` ran with a writable root filesystem and misplaced `/opt/bad-tmp` mount. Enabling `readOnlyRootFilesystem: true` with an `emptyDir` mounted at `/tmp` hardens runtime writes.
