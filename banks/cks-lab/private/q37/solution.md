```bash
# 1. Inspect current privilege escalation setting
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].securityContext.allowPrivilegeEscalation}{"\n"}'

# 2. Disable privilege escalation and recreate the Pod
sed -i.bak 's/allowPrivilegeEscalation: true/allowPrivilegeEscalation: false/' /opt/course/cks-q37-pe.yaml && rm -f /opt/course/cks-q37-pe.yaml.bak
kubectl replace --force -f /opt/course/cks-q37-pe.yaml

# 3. Verify updated setting
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].securityContext.allowPrivilegeEscalation}{"\n"}'
```

**Root cause & fix:** Leaving `allowPrivilegeEscalation: true` allows setuid escalation inside containers. Setting it to `false` enforces the kernel `no_new_privs` bit.
