```bash
# 1. Inspect current pod securityContext
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.securityContext}{"\n"}'

# 2. Set non-root UID and RuntimeDefault seccomp profile, then recreate the Pod
sed -i.bak   -e 's/runAsUser: 0/runAsUser: {{.uid}}/'   -e 's/type: Unconfined/type: RuntimeDefault/'   /opt/course/cks-q03-seccomp-pod.yaml && rm -f /opt/course/cks-q03-seccomp-pod.yaml.bak
kubectl replace --force -f /opt/course/cks-q03-seccomp-pod.yaml

# 3. Verify updated securityContext
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.securityContext.runAsUser} / {.spec.securityContext.seccompProfile.type}{"\n"}'
```

**Root cause & fix:** Running as UID `0` with `seccompProfile.type: Unconfined` exposes the full Linux syscall surface with root privileges. Setting `runAsUser: {{.uid}}` and `RuntimeDefault` drops root and enforces container-runtime syscall filtering.
