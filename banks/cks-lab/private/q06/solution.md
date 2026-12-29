```bash
# 1. Diagnose live cluster state
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.automountServiceAccountToken}{"\n"}'

# 2. Fix live resource directly
kubectl get pod {{.pod}} -n {{.namespace}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); o["spec"]["automountServiceAccountToken"]=False; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.automountServiceAccountToken}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` automounted a ServiceAccount token it does not need. Setting `automountServiceAccountToken: false` prevents token theft on compromise.
