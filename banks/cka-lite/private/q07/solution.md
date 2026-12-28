```bash
# 1. Inspect the drifted StorageClass manifest
cat /opt/course/cka-q07-sc.yaml

# 2. Fix volumeBindingMode and reclaimPolicy in place and replace the immutable StorageClass
sed -i.bak   -e 's/volumeBindingMode: Immediate/volumeBindingMode: WaitForFirstConsumer/'   -e 's/reclaimPolicy: Recycle/reclaimPolicy: {{.reclaim}}/'   /opt/course/cka-q07-sc.yaml && rm -f /opt/course/cka-q07-sc.yaml.bak
kubectl replace --force -f /opt/course/cka-q07-sc.yaml

# 3. Verify StorageClass fields
kubectl get storageclass {{.sc}} -o jsonpath='{.volumeBindingMode} / {.reclaimPolicy}{"\n"}'
```

**Root cause & fix:** `StorageClass/{{.sc}}` used `Immediate` binding and a deprecated `Recycle` reclaim policy. Updating both fields in `/opt/course/cka-q07-sc.yaml` and recreating the StorageClass ensures volumes wait for pod scheduling and honor `{{.reclaim}}`.
