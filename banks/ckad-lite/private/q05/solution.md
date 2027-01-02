```bash
# 1. Diagnose live cluster state
kubectl describe pod {{.pod}} -n {{.namespace}}

# 2. Fix live resource directly
kubectl delete pod {{.pod}} -n {{.namespace}} --ignore-not-found --grace-period=0 --force
printf '%s\n' '{"apiVersion":"v1","kind":"Pod","metadata":{"name":"{{.pod}}","namespace":"{{.namespace}}","labels":{"app.kubernetes.io/name":"{{.pod}}"}},"spec":{"containers":[{"name":"web","image":"nginx:1.27-alpine","ports":[{"containerPort":80}],"readinessProbe":{"httpGet":{"path":"/","port":80},"initialDelaySeconds":{{.delay}},"periodSeconds":5},"resources":{"requests":{"cpu":"25m","memory":"32Mi"},"limits":{"memory":"128Mi"}}}]}}' | kubectl apply -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].readinessProbe.initialDelaySeconds}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` marked itself unready immediately because `initialDelaySeconds` was `0`. Updating the readiness probe delay to `{{.delay}}` seconds gives the app time to warm up.
