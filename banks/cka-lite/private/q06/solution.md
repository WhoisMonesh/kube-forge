```bash
# 1. Inspect current PVC request
kubectl get pvc {{.pvc}} -n {{.namespace}} -o jsonpath='{.spec.resources.requests.storage}{"\n"}'

# 2. Update the storage request in place and recreate the PVC cleanly
sed -i.bak 's/storage: 256Mi/storage: {{.size}}/' /opt/course/cka-q06-pvc.yaml && rm -f /opt/course/cka-q06-pvc.yaml.bak
kubectl replace --force -f /opt/course/cka-q06-pvc.yaml

# 3. Verify updated PVC request
kubectl get pvc {{.pvc}} -n {{.namespace}} -o jsonpath='{.spec.resources.requests.storage}{"\n"}'
```

**Root cause & fix:** `PersistentVolumeClaim/{{.pvc}}` was staged with `256Mi` instead of `{{.size}}`. Updating the staged manifest and force-replacing the PVC aligns capacity with the workload requirement.
