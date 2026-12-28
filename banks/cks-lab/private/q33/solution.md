```bash
# 1. Inspect current pod UID and fsGroup
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.securityContext}{"\n"}'

# 2. Set non-root UID and fsGroup in place and recreate the Pod
sed -i.bak   -e 's/runAsUser: 0/runAsUser: {{.uid}}/'   -e 's/fsGroup: 0/fsGroup: {{.uid}}/'   /opt/course/cks-q33-uid.yaml && rm -f /opt/course/cks-q33-uid.yaml.bak
kubectl replace --force -f /opt/course/cks-q33-uid.yaml

# 3. Verify updated securityContext
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.securityContext.runAsUser} / {.spec.securityContext.fsGroup}{"\n"}'
```

**Root cause & fix:** Running processes and owning volumes as UID/GID `0` expands container-breakout risk. Assigning both `runAsUser` and `fsGroup` to `{{.uid}}` enforces non-root execution and volume ownership.
