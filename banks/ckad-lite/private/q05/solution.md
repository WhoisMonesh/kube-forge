```bash
# 1. Diagnose live cluster state
kubectl describe pod {{.pod}} -n {{.namespace}}

# 2. Fix live resource directly
kubectl get pod {{.pod}} -n {{.namespace}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); o["spec"]["containers"][0]["readinessProbe"]["initialDelaySeconds"]={{.delay}}; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].readinessProbe.initialDelaySeconds}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` marked itself unready immediately because `initialDelaySeconds` was `0`. Updating the readiness probe delay to `{{.delay}}` seconds gives the app time to warm up.
