```bash
# 1. Inspect current PV capacity and reclaimPolicy
kubectl get pv {{.pv}} -o jsonpath='{.spec.capacity.storage} / {.spec.persistentVolumeReclaimPolicy}{"\n"}'

# 2. Update capacity and reclaim policy in place and replace the PV
sed -i.bak   -e 's/storage: 500Mi/storage: {{.size}}/'   -e 's/persistentVolumeReclaimPolicy: Delete/persistentVolumeReclaimPolicy: Retain/'   /opt/course/cka-q64-pv.yaml && rm -f /opt/course/cka-q64-pv.yaml.bak
kubectl replace --force -f /opt/course/cka-q64-pv.yaml

# 3. Verify updated PV
kubectl get pv {{.pv}} -o jsonpath='{.spec.capacity.storage} / {.spec.persistentVolumeReclaimPolicy}{"\n"}'
```

**Root cause & fix:** `PersistentVolume/{{.pv}}` was provisioned at `500Mi` with `Delete` reclaim policy. Updating capacity to `{{.size}}` and setting `Retain` safeguards archival data against accidental claim deletion.
