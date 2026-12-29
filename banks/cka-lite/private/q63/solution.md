```bash
# 1. Diagnose live cluster state
kubectl get pod {{.pod}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl get pod {{.pod}} -n {{.namespace}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); o["spec"]["containers"][0]["env"][0]["valueFrom"]["secretKeyRef"]["name"]="{{.secret}}"; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].env[0].valueFrom.secretKeyRef.name}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` referenced nonexistent Secret `wrong-secret-name`. Recreating the Pod referencing `{{.secret}}` restores credential injection.
