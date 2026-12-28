```bash
# 1. Inspect current privileged flag
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].securityContext.privileged}{"\n"}'

# 2. Disable privileged mode and recreate the Pod
sed -i.bak 's/privileged: true/privileged: false/' /opt/course/cks-q40-priv.yaml && rm -f /opt/course/cks-q40-priv.yaml.bak
kubectl replace --force -f /opt/course/cks-q40-priv.yaml

# 3. Verify privileged is false
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].securityContext.privileged}{"\n"}'
```

**Root cause & fix:** Privileged containers bypass kernel isolation boundaries and grant host device access. Setting `privileged: false` restores standard container sandboxing.
