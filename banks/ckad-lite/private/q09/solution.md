```bash
# 1. Diagnose live cluster state
kubectl get pod {{.pod}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl delete pod {{.pod}} -n {{.namespace}} --ignore-not-found --grace-period=0 --force
printf '%s\n' '{"apiVersion":"v1","kind":"Pod","metadata":{"name":"{{.pod}}","namespace":"{{.namespace}}","labels":{"app.kubernetes.io/name":"{{.pod}}"}},"spec":{"initContainers":[{"name":"log-shipper","image":"busybox:1.37","restartPolicy":"Always","command":["sh","-c","tail -F /var/log/app/events.log 2>/dev/null || sleep 3600"],"volumeMounts":[{"name":"logs","mountPath":"/var/log/app"}]}],"containers":[{"name":"app","image":"busybox:1.37","command":["sh","-c","echo started >> /var/log/app/events.log && sleep 3600"],"volumeMounts":[{"name":"logs","mountPath":"/var/log/app"}]}],"volumes":[{"name":"logs","emptyDir":{}}]}}' | kubectl apply -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.initContainers[0].restartPolicy}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` ran `log-shipper` with `restartPolicy: Never`, so it exited before the app stayed up. Setting `restartPolicy: Always` turns it into a native Kubernetes sidecar.
