```bash
# 1. Diagnose live cluster state
kubectl get pod {{.pod}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl delete pod {{.pod}} -n {{.namespace}} --ignore-not-found --grace-period=0 --force
printf '%s\n' '{"apiVersion":"v1","kind":"Pod","metadata":{"name":"{{.pod}}","namespace":"{{.namespace}}"},"spec":{"containers":[{"name":"app","image":"busybox:1.37","command":["sh","-c","sleep 3600"],"volumeMounts":[{"name":"data-vol","mountPath":"/data"}],"resources":{"requests":{"cpu":"10m","memory":"16Mi"},"limits":{"memory":"32Mi"}}}],"volumes":[{"name":"data-vol","persistentVolumeClaim":{"claimName":"{{.pvc}}"}}]}}' | kubectl apply -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].volumeMounts[0].mountPath} {.spec.volumes[0].persistentVolumeClaim.claimName}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` referenced `wrong-pvc` and mounted `/wrong-data`. Recreating it with `{{.pvc}}` mounted at `/data` restores persistent storage.
