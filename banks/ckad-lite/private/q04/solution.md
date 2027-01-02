```bash
# 1. Inspect ConfigMap server block and live Pod probe
kubectl get configmap {{.pod}}-cfg -n {{.namespace}} -o yaml
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].livenessProbe.httpGet}{"\n"}'

# 2. Replace Pod fixing both liveness path and port
kubectl get pod {{.pod}} -n {{.namespace}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); hp=o["spec"]["containers"][0]["livenessProbe"]["httpGet"]; hp["path"]="{{.path}}"; hp["port"]=8080; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify probe and Pod status
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='phase={.status.phase} path={.spec.containers[0].livenessProbe.httpGet.path} port={.spec.containers[0].livenessProbe.httpGet.port}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` probed `/wrong-health-endpoint` on port `80`, whereas `ConfigMap/{{.pod}}-cfg` serves `{{.path}}` on port `8080`. Updating both fields resolves the probe failures.
