```bash
# 1. Inspect current imagePullPolicy
kubectl get deployment {{.dep}} -n {{.namespace}} -o jsonpath='{.spec.template.spec.containers[0].imagePullPolicy}{"\n"}'

# 2. Switch imagePullPolicy to IfNotPresent and re-apply
sed -i.bak 's/imagePullPolicy: Always/imagePullPolicy: IfNotPresent/' /opt/course/cka-q60-pullpolicy.yaml && rm -f /opt/course/cka-q60-pullpolicy.yaml.bak
kubectl apply -f /opt/course/cka-q60-pullpolicy.yaml

# 3. Verify updated pull policy
kubectl get deployment {{.dep}} -n {{.namespace}} -o jsonpath='{.spec.template.spec.containers[0].imagePullPolicy}{"\n"}'
```

**Root cause & fix:** Setting `imagePullPolicy: Always` on an immutable version tag caused unnecessary registry pulls on restart. Changing it to `IfNotPresent` reuses the cached node image safely.
