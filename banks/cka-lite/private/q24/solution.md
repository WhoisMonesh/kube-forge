```bash
# 1. Inspect nginx ConfigMap and Pod probes
kubectl get configmap {{.pod}}-nginx -n {{.namespace}} -o yaml
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='liveness={.spec.containers[0].livenessProbe.httpGet} readiness={.spec.containers[0].readinessProbe.httpGet}{"\n"}'

# 2. Replace Pod fixing both probe path and probe port
kubectl delete pod {{.pod}} -n {{.namespace}} --ignore-not-found --grace-period=0 --force
printf '%s\n' '{"apiVersion":"v1","kind":"Pod","metadata":{"name":"{{.pod}}","namespace":"{{.namespace}}","labels":{"app":"{{.pod}}"}},"spec":{"containers":[{"name":"web","image":"nginx:1.27-alpine","ports":[{"containerPort":8080}],"livenessProbe":{"httpGet":{"path":"/healthz","port":8080},"initialDelaySeconds":2,"periodSeconds":5},"readinessProbe":{"httpGet":{"path":"/healthz","port":8080},"initialDelaySeconds":2,"periodSeconds":5},"volumeMounts":[{"name":"nginx-cfg","mountPath":"/etc/nginx/conf.d/default.conf","subPath":"default.conf"}],"resources":{"requests":{"cpu":"10m","memory":"16Mi"},"limits":{"memory":"64Mi"}}}],"volumes":[{"name":"nginx-cfg","configMap":{"name":"{{.pod}}-nginx"}}]}}' | kubectl apply -f -

# 3. Verify updated probes and Running status
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='phase={.status.phase} live={.spec.containers[0].livenessProbe.httpGet.path} readyPort={.spec.containers[0].readinessProbe.httpGet.port}{"\n"}'
```

**Root cause & fix:** Dual probe fault: `livenessProbe` hit `/wrong-healthz-endpoint` and `readinessProbe` targeted port `80` instead of `8080`. Updating both fields to match `ConfigMap/{{.pod}}-nginx` stabilizes the pod.
