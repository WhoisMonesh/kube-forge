```bash
# 1. Diagnose live cluster state
kubectl describe pod {{.pod}} -n {{.namespace}}

# 2. Fix live resource directly
kubectl get pod {{.pod}} -n {{.namespace}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); o["spec"]["containers"][0]["readinessProbe"]["httpGet"]["path"]="/"; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].readinessProbe.httpGet.path}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` failed readiness checks because `httpGet.path` hit `/broken-ready`. Updating it to `/` restores healthy agent readiness.
