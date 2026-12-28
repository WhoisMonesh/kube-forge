```bash
# 1. Inspect current rootfs setting
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].securityContext.readOnlyRootFilesystem}{"\n"}'

# 2. Enforce read-only root filesystem and recreate the Pod
sed -i.bak 's/readOnlyRootFilesystem: false/readOnlyRootFilesystem: true/' /opt/course/cks-q36-ro.yaml && rm -f /opt/course/cks-q36-ro.yaml.bak
kubectl replace --force -f /opt/course/cks-q36-ro.yaml

# 3. Verify updated securityContext
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].securityContext.readOnlyRootFilesystem}{"\n"}'
```

**Root cause & fix:** Writable root filesystems allow attackers to drop binaries or modify runtime files in place. Setting `readOnlyRootFilesystem: true` locks the container image layer.
