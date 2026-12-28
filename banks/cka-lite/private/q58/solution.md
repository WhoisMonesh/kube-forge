```bash
# 1. Inspect current initContainer name
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.initContainers[0].name}{"\n"}'

# 2. Rename initContainer in place and recreate the immutable Pod
sed -i.bak 's/name: broken-init/name: prepare/' /opt/course/cka-q58-init.yaml && rm -f /opt/course/cka-q58-init.yaml.bak
kubectl replace --force -f /opt/course/cka-q58-init.yaml

# 3. Verify initContainer name and pod phase
kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.status.phase} {.spec.initContainers[0].name}{"\n"}'
```

**Root cause & fix:** The initContainer was named `broken-init` instead of the standardized `prepare`, breaking monitoring queries. Renaming it in `/opt/course/cka-q58-init.yaml` and recreating the Pod restores compliance.
