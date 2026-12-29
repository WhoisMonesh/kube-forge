```bash
# 1. Diagnose live cluster state
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.priorityClassName}{"\n"}'

# 2. Fix live resource directly
kubectl get pod {{.pod}} -n {{.namespace}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); o["spec"]["priorityClassName"]="system-cluster-critical"; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify live outcome
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.priorityClassName}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` ran with `default-low` priority, risking preemption under memory pressure. Recreating the Pod with `system-cluster-critical` protects it.
