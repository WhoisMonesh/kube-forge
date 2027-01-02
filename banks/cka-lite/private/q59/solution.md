```bash
# 1. Diagnose live cluster state
kubectl get pod {{.pod}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl delete pod {{.pod}} -n {{.namespace}} --ignore-not-found --grace-period=0 --force
printf '%s\n' '{"apiVersion":"v1","kind":"Pod","metadata":{"name":"{{.pod}}","namespace":"{{.namespace}}","labels":{"app":"{{.pod}}"}},"spec":{"containers":[{"name":"app","image":"busybox:1.37","command":["sh","-c","while true; do date >> /var/log/app.log; sleep 5; done"],"volumeMounts":[{"name":"logs","mountPath":"/var/log"}],"resources":{"requests":{"cpu":"10m","memory":"16Mi"},"limits":{"memory":"32Mi"}}},{"name":"log-shipper","image":"busybox:1.37","command":["sh","-c","tail -n+1 -F /var/log/app.log"],"volumeMounts":[{"name":"logs","mountPath":"/var/log"}],"resources":{"requests":{"cpu":"10m","memory":"16Mi"},"limits":{"memory":"32Mi"}}}],"volumes":[{"name":"logs","emptyDir":{}}]}}' | kubectl apply -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[1].name}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` ran legacy sidecar name `legacy-tailer`. Recreating it with `log-shipper` restores logging contract compliance.
