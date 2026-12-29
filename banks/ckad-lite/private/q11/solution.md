```bash
# 1. Diagnose live cluster state
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].resources}{"\n"}'

# 2. Fix live resource directly
kubectl get pod {{.pod}} -n {{.namespace}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); o["spec"]["containers"][0]["resources"]["limits"]["memory"]="{{.memLim}}"; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].resources.limits.memory}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` had an undersized `32Mi` memory limit. Updating `limits.memory` to `{{.memLim}}` while preserving `requests.memory` prevents OOM throttling.
