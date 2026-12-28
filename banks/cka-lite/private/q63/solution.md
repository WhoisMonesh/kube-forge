```bash
# 1. Inspect current secretKeyRef
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].env[0].valueFrom.secretKeyRef.name}{"\n"}'

# 2. Point secretKeyRef to the existing Secret and recreate the immutable Pod
sed -i.bak 's/name: wrong-secret-name/name: {{.secret}}/' /opt/course/cka-q63-secret-env.yaml && rm -f /opt/course/cka-q63-secret-env.yaml.bak
kubectl replace --force -f /opt/course/cka-q63-secret-env.yaml

# 3. Verify Secret and env ref
kubectl get secret {{.secret}} -n {{.namespace}}
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].env[0].valueFrom.secretKeyRef.name}{"\n"}'
```

**Root cause & fix:** `Pod/{{.pod}}` referenced `wrong-secret-name` instead of `{{.secret}}`, preventing container startup. Updating `secretKeyRef.name` and force-replacing resolves the configuration error.
