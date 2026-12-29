```bash
# 1. Diagnose live cluster state
kubectl get storageclass {{.sc}} -o yaml

# 2. Fix live resource directly
kubectl get storageclass {{.sc}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); o["volumeBindingMode"]="WaitForFirstConsumer"; o["reclaimPolicy"]="{{.reclaim}}"; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify live outcome
kubectl get storageclass {{.sc}} -o jsonpath='{.volumeBindingMode} {.reclaimPolicy}{"\n"}'
```

**Root cause & fix:** `StorageClass/{{.sc}}` used `Immediate` binding and `Recycle` reclaim policy, which are immutable on existing StorageClasses. Replacing it live with `WaitForFirstConsumer` and `{{.reclaim}}` enforces topology-aware dynamic provisioning.
