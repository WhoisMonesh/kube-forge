```bash
# 1. Diagnose live cluster state
kubectl get priorityclass {{.pc}} -o yaml

# 2. Fix live resource directly
kubectl get priorityclass {{.pc}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); o["value"]={{.value}}; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify live outcome
kubectl get priorityclass {{.pc}} -o jsonpath='{.value}{"\n"}'
```

**Root cause & fix:** `PriorityClass/{{.pc}}` carried value `500` (immutable in Kubernetes). Recreating it with value `{{.value}}` gives critical workloads proper scheduling priority.
