```bash
# 1. Diagnose live cluster state
kubectl get job {{.job}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl get job {{.job}} -n {{.namespace}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); o["spec"]["completions"]={{.completions}}; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify live outcome
kubectl get job {{.job}} -n {{.namespace}} -o jsonpath='{.spec.completions}{"\n"}'
```

**Root cause & fix:** `Job/{{.job}}` was configured with `completions: 1`. Because Job completion counts are immutable, replacing the Job with `completions: {{.completions}}` executes all required batch runs.
