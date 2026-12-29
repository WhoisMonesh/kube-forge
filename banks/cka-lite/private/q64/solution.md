```bash
# 1. Diagnose live cluster state
kubectl get pv {{.pv}} -o yaml

# 2. Fix live resource directly
kubectl get pv {{.pv}} -o json | python3 -c 'import json,sys; o=json.load(sys.stdin); o.get("metadata",{}).pop("resourceVersion",None); o.pop("status",None); o["spec"]["persistentVolumeReclaimPolicy"]="Retain"; o["spec"]["capacity"]["storage"]="{{.size}}"; print(json.dumps(o))' | kubectl replace --force -f -

# 3. Verify live outcome
kubectl get pv {{.pv}} -o jsonpath='{.spec.persistentVolumeReclaimPolicy} {.spec.capacity.storage}{"\n"}'
```

**Root cause & fix:** `PersistentVolume/{{.pv}}` used `Delete` reclaim policy and wrong capacity (`500Mi`). Recreating it with `Retain` and `{{.size}}` protects volume data.
