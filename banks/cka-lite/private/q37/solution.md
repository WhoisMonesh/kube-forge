```bash
# 1. Diagnose live cluster state
kubectl get crd backupschedules.{{.group}} -o yaml

# 2. Fix live resource directly
kubectl get crd backupschedules.{{.group}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); o["spec"]["scope"]="Namespaced"; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify live outcome
kubectl get crd backupschedules.{{.group}} -o jsonpath='{.spec.scope}{"\n"}'
```

**Root cause & fix:** `CustomResourceDefinition/backupschedules.{{.group}}` was registered with `Cluster` scope. Recreating it as `Namespaced` isolates backup schedules per namespace.
