```bash
# 1. Inspect current host namespace flags
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.hostPID} / {.spec.hostNetwork}{"\n"}'

# 2. Disable hostPID and hostNetwork in place and recreate the Pod
sed -i.bak   -e 's/hostPID: true/hostPID: false/'   -e 's/hostNetwork: true/hostNetwork: false/'   /opt/course/cks-q31-hostns.yaml && rm -f /opt/course/cks-q31-hostns.yaml.bak
kubectl replace --force -f /opt/course/cks-q31-hostns.yaml

# 3. Verify isolation
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.hostPID} / {.spec.hostNetwork}{"\n"}'
```

**Root cause & fix:** Sharing `hostPID` and `hostNetwork` breaks container isolation and exposes host processes and sockets. Setting both to `false` restores namespace boundaries.
