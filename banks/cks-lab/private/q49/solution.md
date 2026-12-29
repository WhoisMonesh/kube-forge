```bash
# 1. Diagnose live cluster state
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].imagePullPolicy}{"\n"}'

# 2. Fix live resource directly
kubectl get pod {{.pod}} -n {{.namespace}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); o["spec"]["containers"][0]["imagePullPolicy"]="Always"; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].imagePullPolicy}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` set `imagePullPolicy: Never`, risking execution of stale/unverified cached images. Recreating it with `Always` ensures fresh registry pulls.
