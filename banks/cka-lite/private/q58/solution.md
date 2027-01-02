```bash
# 1. Diagnose live cluster state
kubectl get pod {{.pod}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl delete pod {{.pod}} -n {{.namespace}} --ignore-not-found --grace-period=0 --force
printf '%s\n' '{"apiVersion":"v1","kind":"Pod","metadata":{"name":"{{.pod}}","namespace":"{{.namespace}}","labels":{"app":"{{.pod}}"}},"spec":{"initContainers":[{"name":"prepare","image":"busybox:1.37","command":["sh","-c","echo ready > /work/status"],"volumeMounts":[{"name":"work","mountPath":"/work"}]}],"containers":[{"name":"app","image":"busybox:1.37","command":["sh","-c","cat /work/status && sleep 3600"],"volumeMounts":[{"name":"work","mountPath":"/work"}],"resources":{"requests":{"cpu":"10m","memory":"16Mi"},"limits":{"memory":"32Mi"}}}],"volumes":[{"name":"work","emptyDir":{}}]}}' | kubectl apply -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.initContainers[0].name} {.status.phase}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` carried drifted initContainer `broken-init`. Recreating it with initContainer `prepare` aligns with workload expectations.
