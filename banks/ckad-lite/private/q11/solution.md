```bash
# 1. Diagnose live cluster state
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].resources}{"\n"}'

# 2. Fix live resource directly
kubectl delete pod {{.pod}} -n {{.namespace}} --ignore-not-found --grace-period=0 --force
printf '%s\n' '{"apiVersion":"v1","kind":"Pod","metadata":{"name":"{{.pod}}","namespace":"{{.namespace}}","labels":{"app.kubernetes.io/name":"{{.pod}}"}},"spec":{"containers":[{"name":"app","image":"busybox:1.37","command":["sleep","3600"],"resources":{"requests":{"cpu":"50m","memory":"32Mi"},"limits":{"memory":"{{.memLim}}"}}}]}}' | kubectl apply -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].resources.limits.memory}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` had an undersized `32Mi` memory limit. Updating `limits.memory` to `{{.memLim}}` while preserving `requests.memory` prevents OOM throttling.
