```bash
# 1. Diagnose live cluster state
kubectl get storageclass {{.sc}} -o yaml

# 2. Fix live resource directly
kubectl delete storageclass {{.sc}} --ignore-not-found
printf '%s\n' '{"apiVersion":"storage.k8s.io/v1","kind":"StorageClass","metadata":{"name":"{{.sc}}","labels":{"storage.kube-forge.io/tier":"regional"}},"provisioner":"rancher.io/local-path","volumeBindingMode":"WaitForFirstConsumer","reclaimPolicy":"{{.reclaim}}","allowVolumeExpansion":true}' | kubectl apply -f -

# 3. Verify live outcome
kubectl get storageclass {{.sc}} -o jsonpath='{.volumeBindingMode} {.reclaimPolicy}{"\n"}'
```

**Root cause & fix:** `StorageClass/{{.sc}}` used `Immediate` binding and the wrong `reclaimPolicy`, which are immutable on existing StorageClasses. Replacing it live with `WaitForFirstConsumer` and `{{.reclaim}}` enforces topology-aware dynamic provisioning.
