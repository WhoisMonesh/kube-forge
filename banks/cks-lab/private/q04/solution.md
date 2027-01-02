```bash
# 1. Diagnose live cluster state
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].securityContext}{"\n"}'

# 2. Fix live resource directly
kubectl delete pod {{.pod}} -n {{.namespace}} --ignore-not-found --grace-period=0 --force
printf '%s\n' '{"apiVersion":"v1","kind":"Pod","metadata":{"name":"{{.pod}}","namespace":"{{.namespace}}","labels":{"app":"{{.pod}}"}},"spec":{"containers":[{"name":"app","image":"busybox:1.37","command":["sh","-c","sleep 3600"],"securityContext":{"readOnlyRootFilesystem":true,"allowPrivilegeEscalation":false,"capabilities":{"drop":["ALL"]}},"resources":{"requests":{"cpu":"10m","memory":"16Mi"},"limits":{"memory":"32Mi"}}}]}}' | kubectl apply -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].securityContext}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` retained default Linux capabilities and a writable root filesystem. Dropping `ALL` capabilities, enabling `readOnlyRootFilesystem`, and blocking privilege escalation hardens the container.
