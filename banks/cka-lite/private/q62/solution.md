```bash
# 1. Diagnose live cluster state
kubectl get pod {{.pod}} -n {{.namespace}} -o yaml
kubectl get configmap {{.cm}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl patch configmap {{.cm}} -n {{.namespace}} --type=merge -p '{"data":{"greeting":"hello"}}'
kubectl get pod {{.pod}} -n {{.namespace}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); o["spec"]["containers"][0]["volumeMounts"][0]["mountPath"]="/etc/cfg"; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify live outcome
kubectl get configmap {{.cm}} -n {{.namespace}} -o jsonpath='{.data.greeting}{"\n"}'
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].volumeMounts[0].mountPath}{"\n"}'
```

**Root cause & fix:** `ConfigMap/{{.cm}}` had drifted `greeting: goodbye` and `Pod/{{.pod}}` mounted it at `/etc/wrong-cfg`. Updating both restores `/etc/cfg` mounting and expected content.
