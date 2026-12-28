```bash
# 1. Inspect current rootfs and mountPath
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].securityContext.readOnlyRootFilesystem} / {.spec.containers[0].volumeMounts[0].mountPath}{"\n"}'

# 2. Enforce readOnlyRootFilesystem and mount scratch volume at /tmp
sed -i.bak   -e 's/readOnlyRootFilesystem: false/readOnlyRootFilesystem: true/'   -e 's|mountPath: /opt/bad-tmp|mountPath: /tmp|'   /opt/course/cks-q38-tmp.yaml && rm -f /opt/course/cks-q38-tmp.yaml.bak
kubectl replace --force -f /opt/course/cks-q38-tmp.yaml

# 3. Verify updated Pod
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].securityContext.readOnlyRootFilesystem} / {.spec.containers[0].volumeMounts[0].mountPath}{"\n"}'
```

**Root cause & fix:** Leaving the rootfs writable while mis-mounting scratch storage at `/opt/bad-tmp` exposed the container layer. Flipping `readOnlyRootFilesystem` to `true` and mounting `emptyDir` at `/tmp` satisfies both hardening and temp-file needs.
