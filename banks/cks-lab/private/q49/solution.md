```bash
# 1. Inspect current imagePullPolicy
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].imagePullPolicy}{"\n"}'

# 2. Enforce imagePullPolicy: Always and recreate the Pod
sed -i.bak 's/imagePullPolicy: Never/imagePullPolicy: Always/' /opt/course/cks-q49-always.yaml && rm -f /opt/course/cks-q49-always.yaml.bak
kubectl replace --force -f /opt/course/cks-q49-always.yaml

# 3. Verify updated pull policy
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].imagePullPolicy}{"\n"}'
```

**Root cause & fix:** Setting `imagePullPolicy: Never` skips registry auth and lets pods reuse stale cached layers across tenants. Enforcing `Always` forces registry verification on every pod start.
