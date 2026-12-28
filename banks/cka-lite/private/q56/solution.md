```bash
# 1. Inspect current StatefulSet serviceName
kubectl get statefulset {{.sts}} -n {{.namespace}} -o jsonpath='{.spec.serviceName}{"\n"}'

# 2. Update serviceName in place and replace the immutable StatefulSet
sed -i.bak 's/wrong-headless-svc/{{.sts}}-svc/' /opt/course/cka-q56-sts.yaml && rm -f /opt/course/cka-q56-sts.yaml.bak
kubectl replace --force -f /opt/course/cka-q56-sts.yaml

# 3. Verify StatefulSet serviceName
kubectl get statefulset {{.sts}} -n {{.namespace}} -o jsonpath='{.spec.serviceName}{"\n"}'
```

**Root cause & fix:** `StatefulSet/{{.sts}}` referenced `wrong-headless-svc` instead of `{{.sts}}-svc`, breaking stable network identity DNS. Updating `serviceName` and force-replacing the StatefulSet fixes DNS registration.
