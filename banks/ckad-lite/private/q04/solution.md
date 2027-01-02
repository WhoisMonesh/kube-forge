```bash
# 1. Inspect ConfigMap server block and live Pod probe
kubectl get configmap {{.pod}}-cfg -n {{.namespace}} -o yaml
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].livenessProbe.httpGet}{"\n"}'

# 2. Replace Pod fixing both liveness path and port
kubectl delete pod {{.pod}} -n {{.namespace}} --ignore-not-found --grace-period=0 --force
printf '%s\n' '{"apiVersion":"v1","kind":"Pod","metadata":{"name":"{{.pod}}","namespace":"{{.namespace}}","labels":{"app":"{{.pod}}"}},"spec":{"containers":[{"name":"web","image":"nginx:1.27-alpine","ports":[{"containerPort":8080}],"livenessProbe":{"httpGet":{"path":"{{.path}}","port":8080},"initialDelaySeconds":2,"periodSeconds":5},"volumeMounts":[{"name":"cfg","mountPath":"/etc/nginx/conf.d/default.conf","subPath":"default.conf"}]}],"volumes":[{"name":"cfg","configMap":{"name":"{{.pod}}-cfg"}}]}}' | kubectl apply -f -

# 3. Verify probe and Pod status
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='phase={.status.phase} path={.spec.containers[0].livenessProbe.httpGet.path} port={.spec.containers[0].livenessProbe.httpGet.port}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` probed `/wrong-health-endpoint` on port `80`, whereas `ConfigMap/{{.pod}}-cfg` serves `{{.path}}` on port `8080`. Updating both fields resolves the probe failures.
