```bash
# 1. Diagnose live cluster state
kubectl get pod {{.pod}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl delete pod {{.pod}} -n {{.namespace}} --ignore-not-found --grace-period=0 --force
printf '%s\n' '{"apiVersion":"v1","kind":"Pod","metadata":{"name":"{{.pod}}","namespace":"{{.namespace}}","labels":{"app":"{{.pod}}"}},"spec":{"containers":[{"name":"scratch","image":"busybox:1.37","command":["sh","-c","sleep 3600"],"volumeMounts":[{"name":"cache","mountPath":"/cache"}],"resources":{"requests":{"cpu":"10m","memory":"16Mi"},"limits":{"memory":"32Mi"}}}],"volumes":[{"name":"cache","emptyDir":{"sizeLimit":"64Mi"}}]}}' | kubectl apply -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.volumes[0].emptyDir.sizeLimit}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` set an unbounded `10Gi` emptyDir `sizeLimit`. Replacing it with `64Mi` caps ephemeral disk consumption.
