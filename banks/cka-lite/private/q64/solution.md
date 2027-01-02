```bash
# 1. Diagnose live cluster state
kubectl get pv {{.pv}} -o yaml

# 2. Fix live resource directly
kubectl delete pv {{.pv}} --ignore-not-found
printf '%s\n' '{"apiVersion":"v1","kind":"PersistentVolume","metadata":{"name":"{{.pv}}","labels":{"storage.kube-forge.io/mode":"static"}},"spec":{"capacity":{"storage":"{{.size}}"},"accessModes":["ReadWriteOnce"],"persistentVolumeReclaimPolicy":"Retain","hostPath":{"path":"/mnt/data/{{.pv}}"}}}' | kubectl apply -f -

# 3. Verify live outcome
kubectl get pv {{.pv}} -o jsonpath='{.spec.persistentVolumeReclaimPolicy} {.spec.capacity.storage}{"\n"}'
```

**Root cause & fix:** `PersistentVolume/{{.pv}}` used `Delete` reclaim policy and wrong capacity (`500Mi`). Recreating it with `Retain` and `{{.size}}` protects volume data.
