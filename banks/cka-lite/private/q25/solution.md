```bash
# 1. Inspect current root filesystem setting and volumeMount
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].securityContext.readOnlyRootFilesystem} {.spec.containers[0].volumeMounts[0].mountPath}{"\n"}'

# 2. Enforce readOnlyRootFilesystem and mount emptyDir at /tmp
sed -i.bak   -e 's/readOnlyRootFilesystem: false/readOnlyRootFilesystem: true/'   -e 's|mountPath: /var/wrong-cache|mountPath: /tmp|'   /opt/course/cka-q25-ro-cache.yaml && rm -f /opt/course/cka-q25-ro-cache.yaml.bak
kubectl replace --force -f /opt/course/cka-q25-ro-cache.yaml

# 3. Verify hardened pod spec
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].securityContext.readOnlyRootFilesystem} {.spec.containers[0].volumeMounts[0].mountPath}{"\n"}'
```

**Root cause & fix:** Container `worker` left `readOnlyRootFilesystem: false` and mounted its scratch volume at `/var/wrong-cache`. Hardening the rootfs to read-only and mounting `cache` at `/tmp` keeps temporary writes isolated without opening the container image layer.
