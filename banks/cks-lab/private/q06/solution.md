```bash
# 1. Inspect current pod token automount setting
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.automountServiceAccountToken}{"\n"}'

# 2. Disable token automount and recreate the immutable Pod
sed -i.bak 's/automountServiceAccountToken: true/automountServiceAccountToken: false/' /opt/course/cks-q06-pod-token.yaml && rm -f /opt/course/cks-q06-pod-token.yaml.bak
kubectl replace --force -f /opt/course/cks-q06-pod-token.yaml

# 3. Verify updated setting
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.automountServiceAccountToken}{"\n"}'
```

**Root cause & fix:** Auto-mounting ServiceAccount tokens inside pods that never call the API expands lateral-movement risk. Disabling `automountServiceAccountToken` removes the token projection from the pod filesystem.
