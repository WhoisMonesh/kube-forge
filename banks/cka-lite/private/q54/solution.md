```bash
# 1. Diagnose live cluster state
kubectl get job {{.job}} -n {{.namespace}} -o yaml

# 2. Fix live resource directly
kubectl get job {{.job}} -n {{.namespace}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); o["spec"]["parallelism"]=2; o["spec"]["completions"]={{.completions}}; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify live outcome
kubectl get job {{.job}} -n {{.namespace}} -o jsonpath='p={.spec.parallelism} c={.spec.completions}{"\n"}'
```

**Root cause & fix:** `Job/{{.job}}` ran sequentially (`parallelism: 1`). Replacing the Job with `parallelism: 2` and `completions: {{.completions}}` enables parallel execution.
