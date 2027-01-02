```bash
# 1. Inspect nginx ConfigMap and Pod probes
kubectl get configmap {{.pod}}-nginx -n {{.namespace}} -o yaml
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='liveness={.spec.containers[0].livenessProbe.httpGet} readiness={.spec.containers[0].readinessProbe.httpGet}{"\n"}'

# 2. Replace Pod fixing both probe path and probe port
kubectl get pod {{.pod}} -n {{.namespace}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); c=o["spec"]["containers"][0]; c["livenessProbe"]["httpGet"]["path"]="/healthz"; c["readinessProbe"]["httpGet"]["port"]=8080; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify updated probes and Running status
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='phase={.status.phase} live={.spec.containers[0].livenessProbe.httpGet.path} readyPort={.spec.containers[0].readinessProbe.httpGet.port}{"\n"}'
```

**Root cause & fix:** Dual probe fault: `livenessProbe` hit `/wrong-healthz-endpoint` and `readinessProbe` targeted port `80` instead of `8080`. Updating both fields to match `ConfigMap/{{.pod}}-nginx` stabilizes the pod.
